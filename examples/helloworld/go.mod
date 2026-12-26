module example.com/helloworld

go 1.27.5

require github.com/zrcoder/ndor v0.0.0 //xgo:class

require (
	github.com/ebitengine/purego v0.11.3 // indirect
	github.com/egoist/mygo v1.0.0-beta.16 // indirect
	github.com/firede/limu v0.6.0 // indirect
	github.com/firede/limu/limumygo v0.6.0 // indirect
	github.com/go-text/typesetting v0.3.5 // indirect
	golang.org/x/image v0.49.0 // indirect
	golang.org/x/text v0.45.0 // indirect
)

replace github.com/zrcoder/ndor => ../..
