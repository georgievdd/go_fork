module example.com/lecture/project

go 1.26.1

require (
	example.com/lecture/library v0.0.0
	github.com/fatih/color v1.18.0
	github.com/pelletier/go-toml v1.9.5
	github.com/pelletier/go-toml/v2 v2.4.3
	golang.org/x/text v0.28.0
	google.golang.org/protobuf v1.36.12
)

require (
	github.com/mattn/go-colorable v0.1.13 // indirect
	github.com/mattn/go-isatty v0.0.20 // indirect
	golang.org/x/sys v0.25.0 // indirect
)

replace example.com/lecture/library => ../library
