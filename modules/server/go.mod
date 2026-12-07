module github.com/shl6688/devbase/modules/server

go 1.26

require (
	github.com/go-chi/chi/v5 v5.5.0
	github.com/go-chi/httprate v0.16.1
	github.com/shl6688/devbase/modules/kernel v0.0.0
	github.com/shl6688/devbase/plugins/foundation v0.0.0
)

require (
	github.com/klauspost/cpuid/v2 v2.2.10 // indirect
	github.com/zeebo/xxh3 v1.0.2 // indirect
	golang.org/x/sys v0.30.0 // indirect
)

replace (
	github.com/shl6688/devbase/modules/kernel => ../kernel
	github.com/shl6688/devbase/plugins/foundation => ../../plugins/foundation
)
