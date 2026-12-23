package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/json/v2"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

const repo = "https://gitee.com/api/v5/repos/rdor/ndor"

var in = bufio.NewReader(os.Stdin)

func main() {
	b, err := os.ReadFile("mygo.json")
	checkErr(err)
	var cfg struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(b, &cfg); err != nil || cfg.Version == "" {
		die("version not found in mygo.json")
	}
	tag := "v" + cfg.Version

	fmt.Println("==> build")
	cmd := exec.Command("go", "tool", "mygo", "build", "-platform", "darwin/arm64,windows/amd64")
	cmd.Stdout, cmd.Stderr, cmd.Stdin = os.Stdout, os.Stderr, os.Stdin
	checkErr(cmd.Run())

	files, _ := filepath.Glob("build/darwin-arm64/*.dmg")
	w, _ := filepath.Glob("build/windows-amd64/*-setup-*.exe")
	files = append(files, w...)
	if len(files) == 0 {
		die("no release assets found")
	}
	var sums bytes.Buffer
	for _, f := range files {
		data, err := os.ReadFile(f)
		checkErr(err)
		fmt.Fprintf(&sums, "%x  %s\n", sha256.Sum256(data), filepath.Base(f))
	}
	checkErr(os.WriteFile("build/SHA256SUMS.txt", sums.Bytes(), 0o644))
	files = append(files, "build/SHA256SUMS.txt")
	fmt.Println("Files to be uploaded:")
	for _, f := range files {
		st, err := os.Stat(f)
		checkErr(err)
		fmt.Printf("%-55s %s\n", f, humanSize(st.Size()))
	}
	fmt.Printf("Upload to Gitee release %s? [y/N] ", tag)
	ans, _ := in.ReadString('\n')
	if strings.ToLower(strings.TrimSpace(ans)) != "y" {
		die("aborted")
	}

	token := promptHidden("Gitee token: ")
	rid := ensureRelease(token, tag)
	fmt.Println("release id:", rid)
	for _, f := range files {
		upload(token, rid, f)
	}
	fmt.Println("==> https://gitee.com/rdor/ndor/releases/tag/" + tag)
}

func promptHidden(prompt string) string {
	fmt.Print(prompt)
	var s string
	if runtime.GOOS == "windows" {
		out, err := exec.Command("powershell", "-NoProfile", "-Command", "$p=Read-Host -AsSecureString; [Runtime.InteropServices.Marshal]::PtrToStringAuto([Runtime.InteropServices.Marshal]::SecureStringToBSTR($p))").Output()
		fmt.Println()
		checkErr(err)
		s = string(out)
	} else {
		stty := func(args ...string) {
			cmd := exec.Command("stty", args...)
			cmd.Stdin = os.Stdin
			_ = cmd.Run()
		}
		stty("-echo")
		s, _ = in.ReadString('\n')
		stty("echo")
		fmt.Println()
	}
	if s = strings.TrimSpace(s); s == "" {
		die("token required")
	}
	return s
}

func req(method, url, ct string, body io.Reader) ([]byte, int) {
	r, err := http.NewRequest(method, url, body)
	checkErr(err)
	if ct != "" {
		r.Header.Set("Content-Type", ct)
	}
	resp, err := http.DefaultClient.Do(r)
	checkErr(err)
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return b, resp.StatusCode
}

func idStr(v any) string {
	switch n := v.(type) {
	case float64:
		return strconv.FormatFloat(n, 'f', 0, 64)
	case string:
		return n
	default:
		s := fmt.Sprint(v)
		if s == "<nil>" {
			return ""
		}
		return s
	}
}

func ensureRelease(token, tag string) string {
	idOf := func(b []byte) string {
		var m map[string]any
		_ = json.Unmarshal(b, &m)
		return idStr(m["id"])
	}
	b, status := req("GET", repo+"/releases/tags/"+tag+"?access_token="+token, "", nil)
	if status != 404 {
		if id := idOf(b); id != "" {
			return id
		}
	}
	body, _ := json.Marshal(map[string]string{"access_token": token, "tag_name": tag, "name": tag, "body": "Ndor " + tag, "target_commitish": "master"})
	b, _ = req("POST", repo+"/releases", "application/json", bytes.NewReader(body))
	id := idOf(b)
	if id == "" {
		die("create release failed: " + string(b))
	}
	return id
}

func upload(token, rid, file string) {
	name := filepath.Base(file)
	fmt.Println("==> upload", name)
	b, _ := req("GET", repo+"/releases/"+rid+"/attach_files?access_token="+token+"&per_page=100", "", nil)
	var items []map[string]any
	_ = json.Unmarshal(b, &items)
	for _, it := range items {
		if fmt.Sprint(it["name"]) == name {
			if id := idStr(it["id"]); id != "" {
				req("DELETE", repo+"/releases/"+rid+"/attach_files/"+id+"?access_token="+token, "", nil)
			}
		}
	}
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	_ = w.WriteField("access_token", token)
	fw, _ := w.CreateFormFile("file", name)
	f, err := os.Open(file)
	checkErr(err)
	_, _ = io.Copy(fw, f)
	f.Close()
	w.Close()
	b2, status := req("POST", repo+"/releases/"+rid+"/attach_files", w.FormDataContentType(), &buf)
	if status >= 300 {
		die("upload failed: " + string(b2))
	}
}

func humanSize(n int64) string {
	switch {
	case n >= 1024*1024:
		return fmt.Sprintf("%.1f MB", float64(n)/1024/1024)
	case n >= 1024:
		return fmt.Sprintf("%.1f KB", float64(n)/1024)
	default:
		return fmt.Sprintf("%d B", n)
	}
}

func checkErr(err error) {
	if err != nil {
		die(err)
	}
}
func die(v any) { fmt.Fprintln(os.Stderr, v); os.Exit(1) }
