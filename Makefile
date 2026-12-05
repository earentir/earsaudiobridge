# EarsAudioBridge Makefile
#
#   make                 this OS/arch, server + client + gui
#   make windows         that OS, all components (linux also builds amd64 + arm64)
#   make gui             this OS/arch, gui only
#   make windows gui     that OS, that component only
#   make linux server    Linux servers (amd64 + arm64)
#   make all             every platform
#
# All builds are CGO_ENABLED=0; -j works (targets are real files).
# OS and component names on the command line are combined (order does not matter).

GO         ?= go
BINDIR     ?= builds
BUILDFLAGS ?= -trimpath
LDFLAGS    ?= -s -w
LDFLAGS_WINDOWS ?= -s -w -H windowsgui

HOSTOS   := $(shell $(GO) env GOOS)
HOSTARCH := $(shell $(GO) env GOARCH)

# Client runs everywhere; server has no macOS runtime support so it is not built there.
CLIENT_PLATFORMS ?= linux/amd64 linux/arm64 darwin/arm64
SERVER_PLATFORMS ?= linux/amd64 linux/arm64
ALL_PLATFORMS    := $(sort $(CLIENT_PLATFORMS) $(SERVER_PLATFORMS))

# Primary release names (no OS/arch suffix):
#   linux/amd64  -> builds/earsaudiobridge-{server,client,gui}
#   windows/amd64 -> builds/earsaudiobridge-{server,client,gui}.exe
# Other platforms -> builds/<cmd>_<os>_<arch>[.exe]
exe            = $(if $(filter windows,$(1)),.exe,)
binpath_suffix = $(BINDIR)/$(1)_$(subst /,_,$(2))$(call exe,$(firstword $(subst /, ,$(2))))
binpath        = $(if $(filter darwin/arm64,$(2)),$(BINDIR)/$(1)_darwin,$(if $(filter linux/amd64,$(2)),$(BINDIR)/$(1),$(if $(filter windows/amd64,$(2)),$(BINDIR)/$(1).exe,$(call binpath_suffix,$(1),$(2)))))

platforms_for_comp = $(if $(filter server,$(1)),$(SERVER_PLATFORMS),$(CLIENT_PLATFORMS))

OS_GOALS   := $(filter linux windows darwin,$(MAKECMDGOALS))
COMP_GOALS := $(filter server client gui,$(MAKECMDGOALS))

ifeq ($(OS_GOALS),)
SELECTED_PLATFORMS := $(HOSTOS)/$(HOSTARCH)
else
SELECTED_PLATFORMS := $(foreach os,$(OS_GOALS),$(filter $(os)/%,$(ALL_PLATFORMS)))
endif

SELECTED_COMPS := $(if $(COMP_GOALS),$(COMP_GOALS),server client gui)

SELECTED_BINS := $(foreach c,$(SELECTED_COMPS),$(foreach p,$(filter $(call platforms_for_comp,$(c)),$(SELECTED_PLATFORMS)),$(call binpath,earsaudiobridge-$(c),$(p))))

CLIENT_BINS := $(foreach p,$(CLIENT_PLATFORMS),$(call binpath,earsaudiobridge-client,$(p)))
SERVER_BINS := $(foreach p,$(SERVER_PLATFORMS),$(call binpath,earsaudiobridge-server,$(p)))
GUI_BINS    := $(foreach p,$(CLIENT_PLATFORMS),$(call binpath,earsaudiobridge-gui,$(p)))

.DEFAULT_GOAL := host

.PHONY: all host linux windows darwin server client gui clients servers vet tidy checksums run-server run-client run-gui clean help FORCE

host linux windows darwin server client gui: $(SELECTED_BINS) ## Current/selected OS × component (see help)
	@:

all: clients servers gui-all ## Every client, server, and panel for every platform

clients: $(CLIENT_BINS) ## All clients, every platform

servers: $(SERVER_BINS) ## All servers, every platform

gui-all: $(GUI_BINS) ## Desktop panel for every client platform

# Primary linux/amd64 artifacts
$(BINDIR)/earsaudiobridge-server: FORCE
	@mkdir -p $(BINDIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GO) build $(BUILDFLAGS) -ldflags '$(LDFLAGS)' -o $@ ./cmd/earsaudiobridge-server

$(BINDIR)/earsaudiobridge-client: FORCE
	@mkdir -p $(BINDIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GO) build $(BUILDFLAGS) -ldflags '$(LDFLAGS)' -o $@ ./cmd/earsaudiobridge-client

$(BINDIR)/earsaudiobridge-gui: FORCE
	@mkdir -p $(BINDIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GO) build $(BUILDFLAGS) -ldflags '$(LDFLAGS)' -o $@ ./cmd/earsaudiobridge-gui

# Primary windows/amd64 artifacts
$(BINDIR)/earsaudiobridge-server.exe: FORCE
	@mkdir -p $(BINDIR)
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 $(GO) build $(BUILDFLAGS) -ldflags '$(LDFLAGS_WINDOWS)' -o $@ ./cmd/earsaudiobridge-server

$(BINDIR)/earsaudiobridge-client.exe: FORCE
	@mkdir -p $(BINDIR)
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 $(GO) build $(BUILDFLAGS) -ldflags '$(LDFLAGS_WINDOWS)' -o $@ ./cmd/earsaudiobridge-client

$(BINDIR)/earsaudiobridge-gui.exe: FORCE
	@mkdir -p $(BINDIR)
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 $(GO) build $(BUILDFLAGS) -ldflags '$(LDFLAGS_WINDOWS)' -o $@ ./cmd/earsaudiobridge-gui

# macOS arm64: builds/<cmd>_darwin
$(BINDIR)/%_darwin: FORCE
	@mkdir -p $(BINDIR)
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 $(GO) build $(BUILDFLAGS) -ldflags '$(LDFLAGS)' -o $@ ./cmd/$(notdir $*)

# Other platforms: builds/<cmd>_<os>_<arch>[.exe]
$(BINDIR)/%: FORCE
	@mkdir -p $(BINDIR)
	CGO_ENABLED=0 GOOS=$(word 2,$(subst _, ,$(basename $(notdir $@)))) GOARCH=$(word 3,$(subst _, ,$(basename $(notdir $@)))) $(GO) build $(BUILDFLAGS) -ldflags '$(LDFLAGS)' -o $@ ./cmd/$(word 1,$(subst _, ,$(basename $(notdir $@))))

FORCE:

vet: ## go vet for all target OSes
	CGO_ENABLED=0 $(GO) vet ./...
	CGO_ENABLED=0 GOOS=windows $(GO) vet ./...
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 $(GO) vet ./...

tidy: ## go mod tidy
	$(GO) mod tidy

checksums: ## SHA256SUMS for everything in builds/
	cd $(BINDIR) && sha256sum earsaudiobridge-* > SHA256SUMS && cat SHA256SUMS

run-server: ## Run the server from source (CONFIG=server.yaml)
	CGO_ENABLED=0 $(GO) run ./cmd/earsaudiobridge-server --config $(or $(CONFIG),server.yaml)

run-client: ## Run the client from source (CONFIG=client.yaml)
	CGO_ENABLED=0 $(GO) run ./cmd/earsaudiobridge-client --config $(or $(CONFIG),client.yaml)

run-gui: ## Run the desktop panel from source (CONFIG=gui.yaml)
	CGO_ENABLED=0 $(GO) run ./cmd/earsaudiobridge-gui --config $(or $(CONFIG),gui.yaml)

clean: ## Remove builds/
	rm -rf $(BINDIR)

help: ## Show this help
	@echo "Usage:"
	@echo "  make                     this OS/arch, server + client + gui"
	@echo "  make linux|windows|darwin  that OS, all components"
	@echo "  make server|client|gui   this OS/arch, that component"
	@echo "  make windows gui         combine OS and component (any order)"
	@echo "  make all                 every platform"
	@echo
	@grep -hE '^[a-zA-Z_-]+:.*## ' $(MAKEFILE_LIST) | sort | awk -F':.*## ' '{printf "  %-12s %s\n", $$1, $$2}'
