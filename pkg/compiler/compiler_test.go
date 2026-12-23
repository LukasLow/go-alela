package compiler

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestGeneratedRenderers(t *testing.T) {
	dir := t.TempDir()
	write := func(name string, b []byte) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", []byte("module example.org/render\n\ngo 1.22\n"))
	for name, source := range map[string]string{
		"Card": `<props>title string; count int</props><article>{title} ({count})<slot/></article>`,
		"Page": `<props>items []string; url string</props><go>
import (
 "strings"
 "fmt"
)
label := strings.ToUpper(fmt.Sprint(r.Method))
</go><Card title={label} count={len(items)}>{#if len(items)>0}{#each items as item, i}<a href="{url}" title='row-{i} {item}' c:show={open.value}>{item}</a>{/each}{:else if label=="GET"}empty{:else}other{/if}</Card>`,
		"Panel":    `<section>{@render children}</section><footer>{@render footer}</footer>`,
		"Snippets": `<Panel>One{#snippet footer}<button disabled={false}>{"<"}</button>{/snippet}Two</Panel>`,
		"Scoped":   `<div class="x"><span>{map[string]int{"}":1}["}"]}</span></div><style>@media screen { .x > span:hover, :global(body) { color: red } }</style><script>if (x) { y() }</script>`,
		"Link":     `<a href=java{props["part"]} data-x={props["part"]}>link</a>`,
	} {
		b, err := Compile(name+".alela", []byte(source), "views", name)
		if err != nil {
			t.Fatal(err)
		}
		write(name+".go", b)
	}
	write("views_test.go", []byte(`package views
 import ("testing";"errors";"strings";"net/http";"regexp")
 type broken struct{}
 func(broken)Write([]byte)(int,error){return 0,errBroken}
 var errBroken=errors.New("broken")
 func TestViews(t *testing.T){
 var b strings.Builder
 r:=&http.Request{Method:"get"}
 if err:=Snippets(&b,r,nil);err!=nil||b.String()!="<section>OneTwo</section><footer><button>&lt;</button></footer>"{t.Fatal(err,b.String())}
 for _,url:=range []string{"JaVaScRiPt:alert(1)"," \tjAVa\nsCriPt:x","data:text/html,test"}{
 b.Reset()
 if err:=Page(&b,r,map[string]any{"items":[]string{"<b>\"&"},"url":url});err!=nil{t.Fatal(err)}
 if got:=b.String();got!="<article>GET (1)<a href=\"#ZgotmplZ\" title=\"row-0 &lt;b&gt;&#34;&amp;\" c:show=\"open.value\">&lt;b&gt;&#34;&amp;</a></article>"{t.Fatal(got)}
 }
 b.Reset()
 if err:=Page(&b,r,nil);err!=nil||b.String()!="<article>GET (0)empty</article>"{t.Fatal(err,b.String())}
 if Page(&b,r,map[string]any{"items":"wrong"})==nil{t.Fatal("missing type error")}
 if !errors.Is(Page(broken{},r,nil),errBroken){t.Fatal("lost writer error")}
 b.Reset()
 if err:=Scoped(&b,r,nil);err!=nil{t.Fatal(err)}
 scope:=regexp.MustCompile("data-a-[0-9a-f]{12}").FindString(b.String())
 if scope==""||strings.Count(b.String(),scope)!=4||!strings.Contains(b.String(),"span["+scope+"]:hover, body")||!strings.Contains(b.String(),"<script>if (x) { y() }</script>"){t.Fatal(b.String())}
 b.Reset()
 if err:=Link(&b,r,map[string]any{"part":"script:x"});err!=nil||!strings.Contains(b.String(),"href=\"#ZgotmplZ\""){t.Fatal(err,b.String())}
 }
 `))
	cmd := exec.Command("go", "test", ".")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOPROXY=off")
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, b)
	}
}

func TestWebMixedCaseRawText(t *testing.T) {
	code, err := CompileWeb("mixed.alela", []byte(`<sCrIpT SRC="/_alela/wasm.js">let x = "</scripted>";</SCRIPT ><sTyLe>@supports(display:grid){ p {display:grid} }</STYLE>`), "views", "View")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"AlelaWASM()", "</scripted>", "</SCRIPT >", "p[data-a-"} {
		if !strings.Contains(string(code), want) {
			t.Errorf("generated code lacks %q:\n%s", want, code)
		}
	}
	if strings.Count(string(code), ".Nonce(r)") != 2 {
		t.Errorf("expected nonces on both raw-text elements:\n%s", code)
	}
}

func TestDiagnostics(t *testing.T) {
	for _, s := range []string{"<div>", "{#if ok}{/each}", "{#each bad}", "<p>{x+}</p>", "<go>if</go>", "<props>bad</props>", "<slot>", "<div onclick={x}/>", "<iframe srcdoc={x}></iframe>", "<p title=\"x>", "<script/>", "<style>.x {</style>", "<Card></Other>", "{:else}", "{#if x}{:else}{:else}{/if}"} {
		if _, err := Compile("bad.alela", []byte(s), "views", "Page"); err == nil || !strings.Contains(err.Error(), "bad.alela:") {
			t.Errorf("%q: %v", s, err)
		}
	}
}

func TestWebScriptTrust(t *testing.T) {
	for _, src := range []string{`<script src={r.URL.Path}></script>`, `<script SRC="/{x}"></script>`, `<script xlink:href={x}></script>`, `<script nonce="fixed"></script>`, `<button onclick="doIt()">x</button>`} {
		if _, err := CompileWeb("test.alela", []byte(src), "views", "View"); err == nil {
			t.Errorf("accepted %s", src)
		}
	}
}

func TestWebUntypedNil(t *testing.T) {
	for _, input := range []string{"nil", "(nil)", "(/*empty*/ nil)"} {
		code, err := CompileWeb("none.alela", []byte("{"+input+"}"), "views", "None")
		if err != nil || !strings.Contains(string(code), ".Text(") {
			t.Errorf("%s: %v\n%s", input, err, code)
		}
	}
}
