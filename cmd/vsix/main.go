// Command vsix packages the declarative Alela extension without Node tooling.
package main

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
)

func main() {
	if err := pack(); err != nil {
		log.Fatal(err)
	}
}
func pack() error {
	source := os.DirFS("pkg/editor/vscode")
	raw, err := fs.ReadFile(source, "package.json")
	if err != nil {
		return err
	}
	var meta struct{ Name, Publisher, Version, DisplayName, Description string }
	if err = json.Unmarshal(raw, &meta); err != nil {
		return err
	}
	license, err := os.ReadFile("LICENSE")
	if err != nil {
		return err
	}
	f, err := os.Create("alela-go.vsix")
	if err != nil {
		return err
	}
	defer f.Close()
	archive := zip.NewWriter(f)
	put := func(path string, data []byte) error {
		w, e := archive.Create(path)
		if e != nil {
			return e
		}
		_, e = w.Write(data)
		return e
	}
	manifest := fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?>
<PackageManifest Version="2.0.0" xmlns="http://schemas.microsoft.com/developer/vsx-schema/2011">
<Metadata><Identity Language="en-US" Id="%s" Version="%s" Publisher="%s"/><DisplayName>%s</DisplayName><Description xml:space="preserve">%s</Description>
<License>extension/LICENSE.txt</License><Categories>Programming Languages,Snippets</Categories><Properties><Property Id="Microsoft.VisualStudio.Code.Engine" Value="^1.75.0"/></Properties></Metadata>
<Installation><InstallationTarget Id="Microsoft.VisualStudio.Code"/></Installation>
<Dependencies/><Assets><Asset Type="Microsoft.VisualStudio.Services.Content.License" Path="extension/LICENSE.txt" Addressable="true"/><Asset Type="Microsoft.VisualStudio.Code.Manifest" Path="extension/package.json" Addressable="true"/></Assets></PackageManifest>`, meta.Name, meta.Version, meta.Publisher, meta.DisplayName, meta.Description)
	if err = put("extension.vsixmanifest", []byte(manifest)); err != nil {
		return err
	}
	if err = put("[Content_Types].xml", []byte(`<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="txt" ContentType="text/plain"/><Default Extension="json" ContentType="application/json"/><Default Extension="vsixmanifest" ContentType="text/xml"/><Default Extension="png" ContentType="image/png"/><Default Extension="svg" ContentType="image/svg+xml"/><Default Extension="md" ContentType="text/markdown"/></Types>`)); err != nil {
		return err
	}
	if err = put("extension/LICENSE.txt", license); err != nil {
		return err
	}
	if err = fs.WalkDir(source, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := fs.ReadFile(source, name)
		if err != nil {
			return err
		}
		if filepath.Ext(name) == ".json" && !json.Valid(data) {
			return fmt.Errorf("invalid JSON in %s", name)
		}
		return put("extension/"+name, data)
	}); err != nil {
		return err
	}
	return archive.Close()
}
