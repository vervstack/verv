# Verv CLI
## verv - is a simple cli tool for managing Go projects

### Installation
```shell
wget -qO- https://github.com/vervstack/verv/releases/latest/download/install.sh | bash
```
Detects your OS/arch (Linux/macOS, amd64/arm64) and installs the matching binary to `~/.local/bin/verv` (no sudo needed). Run as root, it installs to `/usr/local/bin/verv` instead; `verv setup-server` then restricts it to the `verv` group.

#### Install from Russia / when GitHub is unreachable
```shell
curl -fsSL https://vervstack.ru/install.sh | sh
```
The installer tries GitHub first and automatically falls back to this S3 mirror if GitHub is unreachable. The S3 mirror stores the latest version only (`VERV_VERSION` pinning needs GitHub).

Full step-by-step Russian runbook (install without GitHub, CR mirror, Velez deploy, DMS domain and DNS-01 TLS): [docs/rf-runbook.md](docs/rf-runbook.md), also served without GitHub at `https://vervstack.ru/mirror/rf-runbook.md`.

Or, with a Go toolchain:
```shell
go install go.vervstack.ru/verv@latest
```


### Russia / blocked proxies

If Go module downloads are blocked, set `GOPROXY=https://goproxy.io` or set
`VERV_GOPROXY` to a proxy for Verv's `go mod tidy`. If neither is set, Verv retries a failed
`go mod tidy` once with `https://goproxy.io`.

For Docker installation on Ubuntu, set `VERV_DOCKER_REPO_URL` to a mirror's repository base URL.

`verv setup-server` probes Docker Hub and, when it is unreachable, offers a registry mirror.
In non-interactive mode or with `SETUP_ASSUME_YES=1`, it automatically uses
`https://cr-mirror.vervstack.ru`. Set `--docker-mirror` or `DOCKER_MIRROR` to a mirror URL
(a bare host uses HTTPS), or use `none` to opt out. An explicitly empty `--docker-mirror=""`
also opts out; an empty environment variable is treated as unset. An explicit choice takes
precedence even when Docker Hub is reachable.

The mirror is merged into `/etc/docker/daemon.json`, preserving other settings and backing
up an existing file to `daemon.json.bak`. Docker is reloaded, or restarted if reload fails.

Verv downloads its GPG key from `<base>/gpg` and uses the base URL in the apt source.

### Features: 
  - create and manage a Golang projects

### TODO
 - manage cloud infrastructure

### Configuration
Can be used in order to override default settings. All fields are optional to specify

#### Via conf file
You can create verv.yaml file and specify options you'd like to override 
- Either put config next to verv binary  
```
  $GOPATH/bin/verv.yaml
```
- or pass config via flag 
```
  verv [COMMAND] [ARGUMENTS] --cfg ./verv.yaml
```

#### Via environment variables
Alternatively (or additionally) you can specify environment variable(s)
that start with "VERV_" and followed by field name.

##### Configuration structure (all fields are optional)
- **default_project_git_path** - URL path to git system where this package will be available to fetch
```shell
  export VERV_DEFAULT_PROJECT_GIT_PATH=github.com/vervstack
```
- env - object. defines environment handling
  - **path_to_main** - path to main file. Used for project scan. Entrypoint when starts
  ```shell
    export VERV_PATH_TO_MAIN=cmd/proj_name/main.go
  ```
  - **path_to_config** - path to project config file. Used for project scan 
  ```shell
    export VERV_PATH_TO_CONFIG=config/dev.yaml
  ```

#### Config example can be found in internal/config/verv.yaml
```yaml
env:
  path_to_main: 'cmd/proj_name/main.go'
  path_to_config: 'config/dev.yaml'

default_project_git_path: github.com/vervstack
```
#### SPECIAL VARS
Reading examples you might notice that there is a word **proj_name** used to define a project name. 
This is not just an example. In order to make tool more useful some sequences are predefined for internal use.
- proj_name - can be used in order to put actual name of project somewere
```text
example: 
    When you set variable 
    env.path_to_main to "cmd/proj_name/main.go" 
    and create a project named Verv via 
    
    verv init
    
    it creates project with main file at
    "./github.com/vervstack/verv/cmd/verv/main.go"
    
    instead of "./github.com/vervstack/verv/cmd/proj_name/main.go"
```
### THE LAST, NOT THE LEAST on project creation
- ALL project created via verv tool require some url at the begging.
- Bear in mind that project is being created withing the whole path, meaning github.com/vervstack/ folders being created
