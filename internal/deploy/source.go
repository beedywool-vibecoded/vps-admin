package deploy

import (
	"archive/tar"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const (
	BuildAuto       = "auto"
	BuildCompose    = "compose"
	BuildDockerfile = "dockerfile"
	BuildNode       = "node"
	BuildStatic     = "static"

	maxSource = 1 << 30 // 1 GiB unpacked
	maxFiles  = 100_000
)

var composeFiles = []string{"compose.yaml", "compose.yml", "docker-compose.yaml", "docker-compose.yml"}

// Detection is what the panel shows before the first deploy.
type Detection struct {
	Build  string `json:"build"`
	Port   int    `json:"port"`   // container port to proxy to, 0 if unknown
	Reason string `json:"reason"` // human readable
}

type packageJSON struct {
	Scripts map[string]string `json:"scripts"`
}

// Detect picks a build from the file names at the app root.
func Detect(files []string, pkg, dockerfile string) Detection {
	for _, f := range composeFiles {
		if slices.Contains(files, f) {
			return Detection{BuildCompose, 0, "Docker Compose (" + f + "): every service runs as described"}
		}
	}
	if slices.Contains(files, "Dockerfile") {
		port := exposedPort(dockerfile)
		r := "Dockerfile found"
		if port > 0 {
			r += fmt.Sprintf(", it exposes port %d", port)
		}
		return Detection{BuildDockerfile, port, r}
	}
	if slices.Contains(files, "package.json") {
		var p packageJSON
		json.Unmarshal([]byte(pkg), &p)
		if p.Scripts["start"] != "" {
			return Detection{BuildNode, 3000, "Node app: npm run build if present, then npm start with PORT=3000"}
		}
		if p.Scripts["build"] != "" {
			return Detection{BuildStatic, 80, "Static site built with npm run build, served by nginx"}
		}
	}
	if slices.Contains(files, "index.html") {
		return Detection{BuildStatic, 80, "Static site served by nginx"}
	}
	return Detection{"", 0, "Nothing to build found: add a Dockerfile, a compose file, a package.json or an index.html"}
}

var exposeRe = regexp.MustCompile(`(?im)^\s*EXPOSE\s+(\d+)`)

func exposedPort(dockerfile string) int {
	if m := exposeRe.FindStringSubmatch(dockerfile); m != nil {
		p, _ := strconv.Atoi(m[1])
		return p
	}
	return 0
}

// installCmd matches the lockfile so builds are reproducible.
func installCmd(files []string) string {
	switch {
	case slices.Contains(files, "pnpm-lock.yaml"):
		return "corepack enable && pnpm install --frozen-lockfile"
	case slices.Contains(files, "yarn.lock"):
		return "corepack enable && yarn install --frozen-lockfile"
	case slices.Contains(files, "package-lock.json"):
		return "npm ci"
	}
	return "npm install"
}

// Commands override the steps of the generated Dockerfile; empty means the default.
type Commands struct {
	Install, Build, Start string
}

// GeneratedDockerfile returns the Dockerfile for node and static builds.
func GeneratedDockerfile(build string, files []string, hasBuildScript bool, cmd Commands) string {
	install := installCmd(files)
	if cmd.Install != "" {
		install = cmd.Install
	}
	switch build {
	case BuildNode:
		buildStep := "npm run build --if-present"
		if cmd.Build != "" {
			buildStep = cmd.Build
		}
		start := `["npm", "start"]`
		if cmd.Start != "" {
			start = `["sh", "-c", ` + strconv.Quote(cmd.Start) + `]`
		}
		return `FROM node:22-alpine
WORKDIR /app
COPY . .
RUN ` + install + `
RUN ` + buildStep + `
ENV NODE_ENV=production PORT=3000
EXPOSE 3000
CMD ` + start + `
`
	case BuildStatic:
		buildStep := "npm run build"
		if cmd.Build != "" {
			buildStep, hasBuildScript = cmd.Build, true
		}
		if !hasBuildScript {
			return `FROM nginx:1.27-alpine
COPY . /usr/share/nginx/html
EXPOSE 80
`
		}
		return `FROM node:22-alpine AS build
WORKDIR /app
COPY . .
RUN ` + install + `
RUN ` + buildStep + `
RUN for d in dist build out public; do if [ -f "$d/index.html" ]; then cp -r "$d" /site; exit 0; fi; done; echo "no dist/, build/, out/ or public/ folder with an index.html after the build" >&2; exit 1
FROM nginx:1.27-alpine
COPY --from=build /site /usr/share/nginx/html
EXPOSE 80
`
	}
	return ""
}

// Extract unpacks a GitHub tarball into dst, dropping its top-level folder. Escaping
// paths, links and device files are refused or skipped. Everything goes through an
// os.Root, so a link left in a kept folder can't make it write outside dst.
//
// It returns what it wrote, relative to dst with "/" separators and directories ending
// in "/", also when it fails halfway. Modes are set explicitly (0644/0755): the agent runs
// with UMask=0077 and docker COPY keeps the modes, so files would otherwise be 0600 in the
// image and unreadable by non-root users like nginx's workers.
func Extract(r io.Reader, dst string) ([]string, error) {
	gz, err := gzip.NewReader(r)
	if err != nil {
		return nil, err
	}
	tr := tar.NewReader(gz)
	abs, err := filepath.Abs(dst)
	if err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(abs)
	if err != nil {
		return nil, err
	}
	defer root.Close()

	var written []string
	dirs := map[string]bool{}
	// mkdir creates a folder and its parents, each once per extraction.
	var mkdir func(rel string) error
	mkdir = func(rel string) error {
		if rel == "." || dirs[rel] {
			return nil
		}
		if err := mkdir(path.Dir(rel)); err != nil {
			return err
		}
		name := filepath.FromSlash(rel)
		if err := root.Mkdir(name, 0o755); err != nil && !errors.Is(err, fs.ErrExist) {
			return err
		}
		if err := root.Chmod(name, 0o755); err != nil {
			return err
		}
		dirs[rel] = true
		written = append(written, rel+"/")
		return nil
	}

	var total int64
	files := 0
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return written, nil
		}
		if err != nil {
			return written, err
		}
		// GitHub archives wrap everything in "owner-repo-sha/"; pax headers have no slash.
		_, rel, ok := strings.Cut(h.Name, "/")
		if !ok || rel == "" {
			continue
		}
		target := filepath.Join(abs, filepath.FromSlash(rel))
		if target != abs && !strings.HasPrefix(target, abs+string(os.PathSeparator)) {
			return written, fmt.Errorf("archive entry escapes the folder: %s", h.Name)
		}
		if target == abs {
			continue
		}
		if files++; files > maxFiles {
			return written, errors.New("the repository has too many files")
		}
		rel = filepath.ToSlash(target[len(abs)+1:]) // cleaned
		name := filepath.FromSlash(rel)
		switch h.Typeflag {
		case tar.TypeDir:
			if err := mkdir(rel); err != nil {
				return written, err
			}
		case tar.TypeReg:
			if total += h.Size; total > maxSource {
				return written, errors.New("the repository is larger than 1 GiB")
			}
			if err := mkdir(path.Dir(rel)); err != nil {
				return written, err
			}
			mode := os.FileMode(0o644)
			if h.Mode&0o111 != 0 {
				mode = 0o755
			}
			root.Remove(name) // compose keeps its folder across redeploys
			f, err := root.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
			if err != nil {
				return written, err
			}
			written = append(written, rel)
			_, err = io.CopyN(f, tr, h.Size)
			if err == nil {
				err = f.Chmod(mode)
			}
			if cerr := f.Close(); err == nil {
				err = cerr
			}
			if err != nil {
				return written, err
			}
		case tar.TypeSymlink:
			// Only links that stay inside the tree, as written in the repo.
			link := filepath.Join(filepath.Dir(target), h.Linkname)
			if filepath.IsAbs(h.Linkname) || (link != abs && !strings.HasPrefix(link, abs+string(os.PathSeparator))) {
				continue
			}
			if err := mkdir(path.Dir(rel)); err != nil {
				return written, err
			}
			root.Remove(name)
			if err := root.Symlink(h.Linkname, name); err != nil {
				return written, err
			}
			written = append(written, rel)
		}
	}
}

// syncSource unpacks the tarball over a folder kept across redeploys (compose), then
// deletes what the previous tarball wrote and this one no longer has. The list of what
// was written is kept in manifest, outside the folder, so files the app or the admin
// created there (data, .env, uploads) are never in it and stay. Without a manifest (the
// first deploy, or a folder from before this existed) nothing is deleted. It returns the
// removed paths.
func syncSource(r io.Reader, dst, manifest string) ([]string, error) {
	old, hadOld := readManifest(manifest)
	written, err := Extract(r, dst)
	if err != nil {
		// Remember both lists: a later deploy still cleans what this one left halfway.
		writeManifest(manifest, append(old, written...))
		return nil, err
	}
	var removed []string
	if hadOld {
		removed = pruneStale(dst, old, written)
	}
	return removed, writeManifest(manifest, written)
}

func readManifest(p string) ([]string, bool) {
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, false
	}
	var list []string
	if json.Unmarshal(b, &list) != nil {
		return nil, false
	}
	return list, true
}

func writeManifest(p string, list []string) error {
	slices.Sort(list)
	list = slices.Compact(list)
	b, err := json.Marshal(list)
	if err != nil {
		return err
	}
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}

// pruneStale removes the entries of old missing from cur: files and links first, then
// the folders left empty, deepest first. A folder that still holds anything (a file the
// app created there) stays, and so does a path whose type changed since (a folder where
// the repo had a file). Entries are resolved through an os.Root: none can reach outside dst.
func pruneStale(dst string, old, cur []string) []string {
	root, err := os.OpenRoot(dst)
	if err != nil {
		return nil
	}
	defer root.Close()
	keep := make(map[string]bool, len(cur))
	for _, p := range cur {
		keep[p] = true
	}
	var files, dirs, removed []string
	for _, p := range old {
		if keep[p] {
			continue
		}
		dir := strings.HasSuffix(p, "/")
		name := strings.TrimSuffix(p, "/")
		if name == "" || path.IsAbs(name) || path.Clean(name) != name || name == ".." || strings.HasPrefix(name, "../") {
			continue
		}
		if dir {
			dirs = append(dirs, name)
		} else {
			files = append(files, name)
		}
	}
	for _, name := range files {
		if st, err := root.Lstat(filepath.FromSlash(name)); err != nil || st.IsDir() {
			continue
		}
		if root.Remove(filepath.FromSlash(name)) == nil {
			removed = append(removed, name)
		}
	}
	// A child path is always longer than its parent.
	slices.SortFunc(dirs, func(a, b string) int { return len(b) - len(a) })
	for _, name := range dirs {
		if st, err := root.Lstat(filepath.FromSlash(name)); err != nil || !st.IsDir() {
			continue
		}
		if root.Remove(filepath.FromSlash(name)) == nil { // fails unless empty
			removed = append(removed, name+"/")
		}
	}
	return removed
}

// listRoot returns the names at dir, directories with a trailing "/".
func listRoot(dir string) []string {
	entries, _ := os.ReadDir(dir)
	out := make([]string, 0, len(entries))
	for _, e := range entries {
		n := e.Name()
		if e.IsDir() {
			n += "/"
		}
		out = append(out, n)
	}
	return out
}

// safeSubdir resolves the app root folder inside the source tree.
func safeSubdir(src, rel string) (string, error) {
	rel = strings.Trim(filepath.Clean("/"+rel), "/")
	dir := filepath.Join(src, rel)
	if dir != src && !strings.HasPrefix(dir, src+string(os.PathSeparator)) {
		return "", errors.New("invalid root folder")
	}
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		return "", fmt.Errorf("root folder %q not found in the repository", rel)
	}
	return dir, nil
}
