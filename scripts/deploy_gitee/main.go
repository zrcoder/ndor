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
	"slices"
	"strconv"
	"strings"
)

const repo = "https://gitee.com/api/v5/repos/rdor/ndor"

var (
	in         = bufio.NewReader(os.Stdin)
	targetDirs = []string{"darwin-amd64", "darwin-arm64", "darwin-universal", "windows-amd64", "windows-arm64", "linux-amd64", "linux-arm64"}
)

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

	// `task deploy` removes build first, so stale output is not removed here.
	platforms := strings.Join(targetDirs, ",")
	platforms = strings.ReplaceAll(platforms, "-", "/")
	fmt.Println("==> build", platforms)
	cmd := exec.Command("go", "tool", "mygo", "build", "-platform", platforms)
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	cmd.Stdout, cmd.Stderr, cmd.Stdin = os.Stdout, os.Stderr, os.Stdin
	checkErr(cmd.Run())

	files := collectAssets("build")
	if len(files) == 0 {
		die("no release assets found")
	}
	sumsFile := filepath.Join("build", "SHA256SUMS.txt")
	checkErr(writeSums(files, sumsFile))
	files = append(files, sumsFile)
	fmt.Println("Files to be uploaded:")
	for _, f := range files {
		st, err := os.Stat(f)
		checkErr(err)
		fmt.Printf("%-55s %s\n", filepath.Base(f), humanSize(st.Size()))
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

func collectAssets(buildDir string) []string {
	dist := map[string]string{}
	for _, dir := range targetDirs {
		fullDir := filepath.Join(buildDir, dir)
		entries, err := os.ReadDir(fullDir)
		if os.IsNotExist(err) {
			continue
		}
		checkErr(err)
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			name := e.Name()
			path := filepath.Join(fullDir, name)
			switch {
			case name == "PKGBUILD":
				data, err := os.ReadFile(path)
				checkErr(err)
				dst := filepath.Join(buildDir, "PKGBUILD-"+dir)
				checkErr(os.WriteFile(dst, data, 0o644))
				dist["PKGBUILD-"+dir] = dst
			case isPackage(name), strings.HasPrefix(dir, "linux-") && isIcon(name):
				dist[name] = path
			}
		}
	}
	names := make([]string, 0, len(dist))
	for name := range dist {
		names = append(names, name)
	}
	slices.Sort(names)
	files := make([]string, 0, len(names))
	for _, name := range names {
		files = append(files, dist[name])
	}
	return files
}

func isPackage(name string) bool {
	return strings.HasSuffix(name, ".dmg") || strings.HasSuffix(name, ".tar.gz") ||
		strings.HasSuffix(name, ".deb") || strings.HasSuffix(name, ".rpm") ||
		(strings.Contains(name, "-setup-") && strings.HasSuffix(name, ".exe"))
}

func isIcon(name string) bool {
	return strings.HasSuffix(name, "-256x256.png") || strings.HasSuffix(name, "-512x512.png")
}

func writeSums(files []string, dst string) error {
	sorted := slices.Clone(files)
	slices.SortFunc(sorted, func(a, b string) int { return strings.Compare(filepath.Base(a), filepath.Base(b)) })
	var sums bytes.Buffer
	for _, f := range sorted {
		data, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		fmt.Fprintf(&sums, "%x  %s\n", sha256.Sum256(data), filepath.Base(f))
	}
	return os.WriteFile(dst, sums.Bytes(), 0o644)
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
	body, _ := json.Marshal(map[string]string{"access_token": token, "tag_name": tag, "name": tag, "body": "Ndor " + tag, "target_commitish": "main"})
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

func req(method, rawURL, ct string, body io.Reader) ([]byte, int) {
	r, err := http.NewRequest(method, rawURL, body)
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

func checkErr(err error) {
	if err != nil {
		die(err)
	}
}

func die(v any) { fmt.Fprintln(os.Stderr, v); os.Exit(1) }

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
