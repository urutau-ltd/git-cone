;;; guix.scm --- In-tree Guix package definition for git-cone
;;; -*- mode: scheme; -*-
;;; SPDX-License-Identifier: MIT
;;; Copyright © 2026 Urutau-Ltd <softwarelibre@urutau-ltd.org>
;;;
;;; Usage:
;;;   guix build -f guix.scm
;;;   guix shell -D -f guix.scm
;;;
;;; Guix's go-build-system still builds in GOPATH mode.  Rather than turning
;;; every module into a separate Guix package, vendor the module graph once in
;;; a fixed-output derivation (the Guix analogue of Nix's vendorHash) and then
;;; build offline with -mod=vendor.
;;;
;;; Update %go-vendor-hash whenever go.mod or go.sum changes.  To recompute it:
;;;
;;;   git archive HEAD | tar -x -C /tmp/git-cone-src
;;;   (cd /tmp/git-cone-src && CGO_ENABLED=0 go mod vendor)
;;;   guix hash -r /tmp/git-cone-src/vendor

(use-modules (guix)
             (guix base32)
             (guix build-system go)
             (guix gexp)
             (guix git-download)
             (guix packages)
             (guix utils)
             (gnu packages)
             (gnu packages golang)
             (gnu packages nss)
             (gnu packages version-control)
             ((guix licenses)
              #:prefix license:))

(define %project-directory
  (dirname (current-filename)))

(define %version
  "0.15.0")

(define %source
  (local-file %project-directory
              "git-cone-checkout"
              #:recursive? #t
              #:select? (git-predicate %project-directory)))

;; Guix currently ships Go 1.27.3.  go.mod prefers go1.27.4 through its
;; `toolchain' directive, but the build deliberately sets GOTOOLCHAIN=local so
;; it stays offline and reproducible.  Track Guix's Go here; release builders
;; (CI, Docker, Nix) use 1.27.4.
(define %go
  (specification->package "go"))

(define %go-vendor-hash
  (base32 "1x0i62war6ygqwf8nkrikaz9schikx8kddq7z4ldz559apx1f7pa"))

;; Fixed-output derivation: fetch the exact module graph into vendor/.
(define %go-vendor
  (computed-file "git-cone-go-vendor"
                 (with-imported-modules '((guix build utils))
                                        #~(begin
                                            (use-modules (guix build utils))
                                            (let ((go #$(file-append %go
                                                         "/bin/go"))
                                                  (git #$(file-append git
                                                                      "/bin")))
                                              (copy-recursively #$%source
                                                                "src")
                                              (setenv "PATH"
                                                      (string-append git ":"
                                                                     (getenv
                                                                      "PATH")))
                                              (setenv "SSL_CERT_DIR"
                                                      #$(file-append nss-certs
                                                         "/etc/ssl/certs"))
                                              (setenv "GIT_SSL_CAPATH"
                                                      #$(file-append nss-certs
                                                         "/etc/ssl/certs"))
                                              (setenv "GOCACHE"
                                                      (string-append (getcwd)
                                                       "/go-cache"))
                                              (setenv "GOPATH"
                                                      (getcwd))
                                              (setenv "GO111MODULE" "on")
                                              (setenv "GOTOOLCHAIN" "local")
                                              (setenv "GOPROXY"
                                               "https://proxy.golang.org,direct")
                                              (with-directory-excursion "src"
                                                (invoke go "mod" "vendor"))
                                              (copy-recursively "src/vendor"
                                                                #$output))))
                 #:options (list #:hash %go-vendor-hash
                                 #:hash-algo 'sha256
                                 #:recursive? #t)))

(define-public git-cone
  (package
    (name "git-cone")
    (version %version)
    (source
     %source)
    (build-system go-build-system)
    (arguments
     (list
      #:go %go
      #:install-source? #f
      #:import-path "github.com/urutau-ltd/git-cone"
      #:unpack-path "github.com/urutau-ltd/git-cone"
      #:tests? #f
      #:phases
      #~(modify-phases %standard-phases
          (add-after 'unpack 'switch-to-modules
            (lambda* (#:key import-path #:allow-other-keys)
              (setenv "GO111MODULE" "on")
              (setenv "GOTOOLCHAIN" "local")
              (setenv "GOPROXY" "off")
              (setenv "GOFLAGS" "-mod=vendor")
              (setenv "CGO_ENABLED" "0")
              (copy-recursively #$%go-vendor
                                (string-append "src/" import-path "/vendor"))))
          (replace 'build
            (lambda* (#:key import-path #:allow-other-keys)
              (with-directory-excursion (string-append "src/" import-path)
                (invoke "go"
                        "install"
                        "-trimpath"
                        "-buildvcs=false"
                        "-ldflags"
                        (string-append "-s -w -X main.Version="
                                       #$%version)
                        "./cmd/cone"
                        "./cmd/soft")))))))
    (home-page "https://github.com/urutau-ltd/git-cone")
    (synopsis "Security-hardened hard fork of soft-serve")
    (description
     "git-cone is a security-hardened hard fork of soft-serve.  It keeps the
SSH-native TUI, smart HTTP and LFS support, and adds strict mode, audit and
repository-integrity commands, hardened SSH defaults, and optional Gotify
notifications.")
    (license license:expat)))

git-cone
