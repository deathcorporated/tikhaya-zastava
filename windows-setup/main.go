// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"bufio"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const indexURL = "https://raw.githubusercontent.com/deathcorporated/tikhaya-zastava/v1.0.0/modrinth.index.json"
const indexSHA = "4efe929afec0a5693a7846e654acecfdb0b6b004d56b252aa62a84281d252850fd5468b32ab78b86e13248cc0f4dd86b57a35c55c4a4349f4a824601351e74c5"

var pathRule = regexp.MustCompile("^mods/[A-Za-z0-9._+-]+[.]jar$")
var shaRule = regexp.MustCompile("^[a-f0-9]{128}$")

type fileSpec struct {
	Path      string            `json:"path"`
	Hashes    map[string]string `json:"hashes"`
	Downloads []string          `json:"downloads"`
	Size      int64             `json:"fileSize"`
}
type manifest struct {
	Game         string            `json:"game"`
	Format       int               `json:"formatVersion"`
	Dependencies map[string]string `json:"dependencies"`
	Files        []fileSpec        `json:"files"`
}

func cdn(raw string) bool {
	u, e := url.Parse(raw)
	return e == nil && u.Scheme == "https" && u.Host == "cdn.modrinth.com" && u.User == nil && strings.HasPrefix(u.EscapedPath(), "/data/")
}

var web = &http.Client{
	Timeout:       90 * time.Second,
	CheckRedirect: func(req *http.Request, via []*http.Request) error { return http.ErrUseLastResponse },
}

func hash(b []byte) string { s := sha512.Sum512(b); return hex.EncodeToString(s[:]) }
func fetch(raw string, max int64, sha string) ([]byte, error) {
	req, e := http.NewRequest("GET", raw, nil)
	if e != nil {
		return nil, e
	}
	req.Header.Set("User-Agent", "Tikhaya-Zastava-Installer/1.0.0")
	if raw == indexURL {
		req.Header.Set("Pragma", "no-cache")
		req.Header.Set("Cache-Control", "no-cache")
	}
	res, e := web.Do(req)
	if e != nil {
		return nil, e
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP %d for %s", res.StatusCode, raw)
	}
	data, e := io.ReadAll(io.LimitReader(res.Body, max+1))
	if e != nil {
		return nil, e
	}
	if int64(len(data)) > max || hash(data) != sha {
		return nil, fmt.Errorf("SHA-512 verification failed for %s", raw)
	}
	return data, nil
}
func readIndex(data []byte) (manifest, error) {
	var m manifest
	if e := json.Unmarshal(data, &m); e != nil {
		return m, e
	}
	if m.Game != "minecraft" || m.Format != 1 || m.Dependencies["minecraft"] != "1.16.5" || m.Dependencies["fabric-loader"] != "0.16.14" || len(m.Files) != 8 {
		return m, errors.New("Unexpected Minecraft version, Fabric Loader, or file count")
	}
	seen := map[string]bool{}
	for _, f := range m.Files {
		name := strings.ToLower(f.Path)
		if !pathRule.MatchString(f.Path) || seen[name] || len(f.Downloads) != 1 || !cdn(f.Downloads[0]) || !shaRule.MatchString(f.Hashes["sha512"]) || f.Size <= 0 || f.Size > 16*1024*1024 {
			return m, errors.New("Unsafe or invalid manifest file entry")
		}
		seen[name] = true
	}
	return m, nil
}
func localMatches(path string, spec fileSpec) (bool, error) {
	st, e := os.Lstat(path)
	if errors.Is(e, os.ErrNotExist) {
		return false, nil
	}
	if e != nil {
		return false, e
	}
	if !st.Mode().IsRegular() || st.Size() != spec.Size {
		return false, fmt.Errorf("Will not overwrite %s", path)
	}
	f, e := os.Open(path)
	if e != nil {
		return false, e
	}
	defer f.Close()
	h := sha512.New()
	n, e := io.Copy(h, io.LimitReader(f, spec.Size+1))
	if e != nil {
		return false, e
	}
	if n != spec.Size || hex.EncodeToString(h.Sum(nil)) != spec.Hashes["sha512"] {
		return false, fmt.Errorf("Will not overwrite %s", path)
	}
	return true, nil
}
func safeDir(path string) error {
	st, e := os.Lstat(path)
	if e != nil {
		return e
	}
	if !st.IsDir() || st.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("Select a real, existing directory: %s", path)
	}
	return nil
}
func install(dir string, m manifest, get func(string, int64, string) ([]byte, error)) (e error) {
	if e = safeDir(dir); e != nil {
		return e
	}
	target := filepath.Join(dir, "mods")
	if e = safeDir(target); e != nil && !errors.Is(e, os.ErrNotExist) {
		return e
	}
	expected := make(map[string]bool, len(m.Files))
	for _, f := range m.Files {
		expected[strings.ToLower(strings.TrimPrefix(f.Path, "mods/"))] = true
	}
	entries, err := os.ReadDir(target)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	for _, entry := range entries {
		name := strings.ToLower(entry.Name())
		if strings.HasSuffix(name, ".jar") && !expected[name] {
			return fmt.Errorf("Unexpected mod %s; choose a clean separate Fabric profile", entry.Name())
		}
	}
	type staged struct {
		path string
		data []byte
	}
	var ready []staged
	for _, f := range m.Files {
		dest := filepath.Join(target, strings.TrimPrefix(f.Path, "mods/"))
		existing, err := localMatches(dest, f)
		if err != nil {
			return err
		}
		if existing {
			continue
		}
		fmt.Println("Downloading:", filepath.Base(dest))
		data, err := get(f.Downloads[0], f.Size, f.Hashes["sha512"])
		if err != nil {
			return err
		}
		if int64(len(data)) != f.Size || hash(data) != f.Hashes["sha512"] {
			return errors.New("Incorrect download size or hash")
		}
		ready = append(ready, staged{dest, data})
	}
	if len(ready) == 0 {
		return nil
	}
	if err := os.Mkdir(target, 0755); err != nil && !errors.Is(err, os.ErrExist) {
		return err
	}
	if e = safeDir(target); e != nil {
		return e
	}
	var created []string
	defer func() {
		if e != nil {
			for _, p := range created {
				_ = os.Remove(p)
			}
		}
	}()
	for _, f := range ready {
		out, err := os.OpenFile(f.path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
		if err != nil {
			return err
		}
		created = append(created, f.path)
		_, err = out.Write(f.data)
		closeErr := out.Close()
		if err != nil {
			return err
		}
		if closeErr != nil {
			return closeErr
		}
	}
	return nil
}
func line(r *bufio.Reader) (string, error) {
	s, e := r.ReadString('\n')
	return strings.TrimSpace(s), e
}
func run(r *bufio.Reader) error {
	fmt.Println("Tikhaya Zastava | Minecraft Java 1.16.5 | Fabric Loader 0.16.14")
	fmt.Println("First create a separate Fabric 1.16.5 profile in SKlauncher and close Minecraft.")
	fmt.Println("Use Open Folder in SKlauncher and paste the existing game directory here.")
	fmt.Print("Game directory: ")
	path, e := line(r)
	if e != nil {
		return e
	}
	path = strings.Trim(path, "\"")
	if path == "" || !filepath.IsAbs(path) || strings.EqualFold(filepath.Base(filepath.Clean(path)), "mods") {
		return errors.New("Paste the absolute game directory, not its mods subfolder")
	}
	path, e = filepath.EvalSymlinks(path)
	if e != nil {
		return e
	}
	if e = safeDir(path); e != nil {
		return e
	}
	fmt.Println("Install only eight pinned mods into:", filepath.Join(path, "mods"))
	fmt.Println("No Minecraft/Java installation. Existing files will not be overwritten.")
	fmt.Print("Type INSTALL to continue; anything else cancels: ")
	confirm, e := line(r)
	if e != nil {
		return e
	}
	if confirm != "INSTALL" {
		fmt.Println("Cancelled. No files changed.")
		return nil
	}
	raw, e := fetch(indexURL, 65536, indexSHA)
	if e != nil {
		return e
	}
	m, e := readIndex(raw)
	if e != nil {
		return e
	}
	if e = install(path, m, fetch); e != nil {
		return e
	}
	fmt.Println("Done. Launch the separate Fabric profile and create a normal new world.")
	return nil
}
func verifyOnly() error {
	raw, e := fetch(indexURL, 65536, indexSHA)
	if e != nil {
		return e
	}
	m, e := readIndex(raw)
	if e != nil {
		return e
	}
	for _, f := range m.Files {
		data, e := fetch(f.Downloads[0], f.Size, f.Hashes["sha512"])
		if e != nil {
			return e
		}
		if int64(len(data)) != f.Size {
			return fmt.Errorf("Incorrect download size: %s", f.Path)
		}
		fmt.Println("Verified:", f.Path)
	}
	return nil
}
func main() {
	if len(os.Args) == 2 && os.Args[1] == "--verify-only" {
		if e := verifyOnly(); e != nil {
			fmt.Fprintln(os.Stderr, "Error:", e)
			os.Exit(1)
		}
		return
	}
	if len(os.Args) != 1 {
		fmt.Fprintln(os.Stderr, "Usage: Zastava-Setup-Windows-x64.exe [--verify-only]")
		os.Exit(2)
	}

	r := bufio.NewReader(os.Stdin)
	e := run(r)
	if e != nil {
		fmt.Fprintln(os.Stderr, "Error:", e)
	}
	fmt.Print("Press Enter to close.")
	_, _ = line(r)
	if e != nil {
		os.Exit(1)
	}
}
