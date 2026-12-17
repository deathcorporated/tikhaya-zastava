// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestManifest(t *testing.T) {
	raw, e := os.ReadFile("modrinth.index.json")
	if e != nil {
		t.Fatal(e)
	}
	if hash(raw) != indexSHA {
		t.Fatal("manifest hash has changed")
	}
	if _, e = readIndex(raw); e != nil {
		t.Fatal(e)
	}
	bad := bytes.Replace(raw, []byte("https://cdn.modrinth.com/data/"), []byte("https://example.org/data/"), 1)
	if _, e = readIndex(bad); e == nil {
		t.Fatal("accepted external source")
	}
}
func TestNoOverwriteAndIntegrity(t *testing.T) {
	d := t.TempDir()
	b := []byte("new")
	row := fileSpec{Path: "mods/a.jar", Size: 3, Hashes: map[string]string{"sha512": hash(b)}, Downloads: []string{"https://cdn.modrinth.com/data/example/a.jar"}}
	m := manifest{Files: []fileSpec{row}}
	bad := func(string, int64, string) ([]byte, error) { return []byte("bad"), nil }
	good := func(string, int64, string) ([]byte, error) { return b, nil }
	if e := install(d, m, bad); e == nil {
		t.Fatal("accepted mismatch")
	}
	if _, e := os.Stat(filepath.Join(d, "mods")); !os.IsNotExist(e) {
		t.Fatal("created mods dir on checksum failure", e)
	}
	if e := install(d, m, good); e != nil {
		t.Fatal(e)
	}
	if e := install(d, m, bad); e != nil {
		t.Fatal("identical installed file must be reused", e)
	}
	name := filepath.Join(d, "mods", "a.jar")
	if e := os.WriteFile(name, []byte("old"), 0644); e != nil {
		t.Fatal(e)
	}
	if e := install(d, m, good); e == nil {
		t.Fatal("overwrote a different file")
	}
	got, e := os.ReadFile(name)
	if e != nil || string(got) != "old" {
		t.Fatal("original changed", e)
	}
}

func TestUnexpectedJar(t *testing.T) {
	d := t.TempDir()
	if e := os.Mkdir(filepath.Join(d, "mods"), 0755); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(d, "mods", "foreign.JAR"), []byte("old"), 0644); e != nil {
		t.Fatal(e)
	}
	if e := install(d, manifest{}, nil); e == nil {
		t.Fatal("accepted a mixed mod directory")
	}
}
func TestOfficialCDN(t *testing.T) {
	if os.Getenv("ZASTAVA_TEST_CDN") != "1" {
		t.Skip("set ZASTAVA_TEST_CDN=1 for eight official HTTPS downloads")
	}
	data, e := os.ReadFile("modrinth.index.json")
	if e != nil {
		t.Fatal(e)
	}
	if hash(data) != indexSHA {
		t.Fatal("manifest hash")
	}
	m, e := readIndex(data)
	if e != nil {
		t.Fatal(e)
	}
	d := t.TempDir()
	if e = install(d, m, fetch); e != nil {
		t.Fatal(e)
	}
	files, e := os.ReadDir(filepath.Join(d, "mods"))
	if e != nil || len(files) != len(m.Files) {
		t.Fatal("missing files", e)
	}
}
