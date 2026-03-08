package wayland

//go:generate go-wayland-scanner -i ../../protocols/wlr-layer-shell-unstable-v1.xml -o layershell.go -pkg wayland
//go:generate go-wayland-scanner -i ../../protocols/wlr-screencopy-unstable-v1.xml -o screencopy.go -pkg wayland
//go:generate go-wayland-scanner -i ../../protocols/ext-image-copy-capture-v1.xml -o extcapture.go -pkg wayland
//go:generate go-wayland-scanner -i ../../protocols/ext-image-capture-source-v1.xml -o extcapturesource.go -pkg wayland
