;; Development environment for git-cone.
;; Usage:
;;   guix shell -m manifest.scm
;;   make shell
;;
;; The Go toolchain tracks the newest Go in Guix (`go` currently provides
;; 1.27.x).  CGO is only needed by a few developer tools; the Makefile drives
;; govulncheck through Zig (`CC="zig cc"`), and ordinary `go` commands should
;; use CGO_ENABLED=0 (the Makefile already does).
(specifications->manifest (list
                           ;; Go toolchain, language server, and analyzers.
                           "go"
                           "gopls"
                           "govulncheck"
                           ;; This Guix revision builds go-staticcheck with
                           ;; Go 1.26; `make lint` can fail on Go 1.27 export
                           ;; data until Guix rebuilds it with Go 1.27.
                           "go-staticcheck"
                           "go-tools"
                           "gofumpt"
                           "gotestsum"

                           ;; Build, VCS, SSH, and container tooling.
                           "make"
                           "git"
                           "git-lfs"
                           "openssh"
                           "zig"
                           "podman"
                           "podman-compose"

                           ;; Runtime and test helpers.
                           "sqlite"
                           "curl"
                           "jq"
                           "nss-certs"
                           "shellcheck"
                           "which"))
