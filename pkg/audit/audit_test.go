package audit

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFixture(t *testing.T, root, name, content string) {
	t.Helper()
	path := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestAuditReportsAtUsefulLinesWithoutExposingValues(t *testing.T) {
	root := t.TempDir()
	token := "ghp_" + strings.Repeat("X", 36)
	secret := "synthetic release credential"
	t.Setenv("ALELA_TEST_SECRET", secret)
	writeFixture(t, root, "routes/+page.alela", `<html>
<head><title>&nbsp;</title></head>
<body>
<a href={"/gone"}>Missing</a>
<a href="javascript:alert(1)">Unsafe</a>
<a href="#unknown">Unknown anchor</a>
<img src="/static/missing.png">
<canvas onclick="event.preventDefault()"></canvas>
</body></html>`)
	writeFixture(t, root, "static/leak.txt", token+"\n"+secret)
	report, err := Check(context.Background(), root, Options{SecretEnv: []string{"ALELA_TEST_SECRET"}})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]int{
		"document-lang": {1}, "document-title": {1}, "local-url": {4, 5, 7},
		"local-anchor": {6}, "image-alt": {7}, "canvas-label": {8}, "inline-event": {8},
		"secret": {1, 2},
	}
	for _, finding := range report {
		lineNumbers := want[finding.Code]
		if len(lineNumbers) == 0 || lineNumbers[0] != finding.Line || finding.Site != "default" {
			t.Fatalf("unexpected finding %s", finding)
		}
		if strings.Contains(finding.String(), token) || strings.Contains(finding.String(), secret) {
			t.Fatal("finding exposed a credential")
		}
		want[finding.Code] = lineNumbers[1:]
	}
	for code, missing := range want {
		if len(missing) > 0 {
			t.Errorf("missing %s at %v (report: %+v)", code, missing, report)
		}
	}
}

func TestAuditResolvesRoutesLayoutsHostsAndAssets(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "sites/atlas/site.json", `{"hosts":["atlas.example"],"icon":"/static/icon.svg"}`)
	writeFixture(t, root, "sites/studio/site.json", `{"hosts":["studio.example"]}`)
	writeFixture(t, root, "sites/atlas/routes/+layout.alela", `<html lang={"en"}><head><title>{projectName}</title></head><body>{children}</body></html>`)
	writeFixture(t, root, "sites/atlas/routes/+page.alela", `<a href="/detail/saturn?q=1&amp;x=2">Saturn</a>
<a href="//studio.example/static/cover.jpg">Studio cover</a>
<a href="https://external.example/broken">Somewhere external</a>
<a href={projectLink(">literal attr text<")}>Dynamic</a>
<img alt="" src="/static/icon.svg" srcset="data:image/gif;base64,abc 1x, /static/icon.svg 2x">
<canvas aria-hidden="true"></canvas>
<canvas aria-labelledby="visual"></canvas>
<!-- <img src="/missing" onclick="ignore()"> -->
<go>discard := "<img src='/missing'>"</go>
<script defer src="/_alela/wasm.js"></script>
<canvas data-wasm="scene" aria-label="Scene"></canvas>`)
	writeFixture(t, root, "sites/atlas/routes/detail/[slug]/+page.alela", "<main>Detail</main>")
	writeFixture(t, root, "sites/atlas/static/icon.svg", "<svg><title>Icon</title></svg>")
	writeFixture(t, root, "sites/atlas/static/css/nested.css", `/* url(/missing.png) */
		i::after{content:"url(/not-a-link)"}
		@import url('another.css');
		@import "another.css";
		div {background:url(../icon.svg)}`)
	writeFixture(t, root, "sites/atlas/static/css/another.css", "")
	writeFixture(t, root, "sites/atlas/wasm/scene/main.go", "package main")
	writeFixture(t, root, "sites/studio/routes/+page.alela", `<html lang="en"><title>Studio</title>
		<img src="/static/cover.jpg" alt="Cover">
		<a href="https://atlas.example/robots.txt">Atlas robot directives</a></html>`)
	writeFixture(t, root, "sites/studio/static/cover.jpg", "")
	// A root-relative reference can only see the atlas site's static directory.
	writeFixture(t, root, "sites/atlas/routes/bad/+page.alela", `<img src="/static/cover.jpg" alt="Cover">`)
	findings, err := Check(context.Background(), root, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 1 || findings[0].Site != "atlas" || findings[0].Code != "local-url" {
		t.Fatalf("unexpected findings: %+v", findings)
	}
}

func TestSecretScanAcrossArtifactChunks(t *testing.T) {
	value := "contained-between-disk-read-boundaries"
	t.Setenv("ALELA_ARTIFACT_SECRET", value)
	dir := t.TempDir()
	writeFixture(t, dir, "binary", string(bytes.Repeat([]byte{0}, 32761))+value)
	err := CheckArtifact(filepath.Join(dir, "binary"), []string{"ALELA_ARTIFACT_SECRET"})
	if err == nil || strings.Contains(err.Error(), value) {
		t.Fatalf("artifact secret was missed or exposed: %v", err)
	}
	writeFixture(t, dir, "clean", "no secret")
	if err := CheckArtifact(filepath.Join(dir, "clean"), []string{"ALELA_ARTIFACT_SECRET"}); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ALELA_MISSING_SECRET", "")
	if _, err := Check(context.Background(), dir, Options{SecretEnv: []string{"ALELA_MISSING_SECRET"}}); err == nil {
		t.Fatal("empty selected secret should fail closed")
	}
}

func TestMarkupKeepsOffsetsForUnicodeAndPartialTags(t *testing.T) {
	// İ lowercases to a shorter string with Go's Unicode casing.
	markupSource := `İ<title>Wüste</TITLE><img alt="'"`
	d := newDocument(markupSource, false)
	if d.tags[0].content != "Wüste" || d.tags[1].attrs["alt"].value != "'" {
		t.Fatalf("unexpected parse: %+v", d.tags)
	}
	if tags := markup(`<img alt="`, true); len(tags) != 1 {
		t.Fatal("partial HTML should not panic")
	}
}

func TestDottedCustomElementAudit(t *testing.T) {
	if componentTag("my-widget.v2") || !componentTag("ui.Button") {
		t.Fatal("expected only ui.Button to be a component")
	}
}
