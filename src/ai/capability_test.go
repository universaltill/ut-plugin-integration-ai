//go:build !wasip1

package ai

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io/fs"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"
)

// methodContract maps each capability that has a method contract to the
// check "this adapter implements the method". A capability declared without
// an entry here fails the drift test (a new capability needs its contract).
var methodContract = map[Capability]func(provider) bool{
	CapabilityIdentify: func(p provider) bool { _, ok := p.(identifier); return ok },
	CapabilityAsk:      func(p provider) bool { _, ok := p.(asker); return ok },
}

// driftErrors lists every disagreement between what p declares and the
// methods it implements.
func driftErrors(p provider) []string {
	var errs []string
	spec := p.spec()
	for _, c := range spec.caps {
		if !slices.Contains(allCapabilities, c) {
			errs = append(errs, "declares "+string(c)+" which is not in allCapabilities")
		}
	}
	for _, c := range allCapabilities {
		check, hasContract := methodContract[c]
		declared := spec.has(c)
		if !hasContract {
			if declared {
				errs = append(errs, "declares "+string(c)+" but no method contract exists")
			}
			continue
		}
		if implemented := check(p); declared != implemented {
			if declared {
				errs = append(errs, "declares "+string(c)+" but does not implement it")
			} else {
				errs = append(errs, "implements "+string(c)+" but does not declare it")
			}
		}
	}
	return errs
}

func adapterTable() map[string]provider {
	return map[string]provider{
		"ollamaProvider": newOllamaProvider("http://x", "m", "a"),
		"compatProvider": newCompatProvider("http://x", "", "m", "a"),
		"openaiProvider": newOpenAIProvider("k", "m", "a"),
		"claudeProvider": newClaudeProvider("k", "m"),
	}
}

func TestAdapterDeclarationsMatchMethods(t *testing.T) {
	for name, p := range adapterTable() {
		if errs := driftErrors(p); len(errs) != 0 {
			t.Errorf("%s: %s", name, strings.Join(errs, "; "))
		}
	}
}

// A new adapter (any type that implements provider, directly or through an
// embedded adapter) must be added to adapterTable, or its declaration is
// never drift-checked. A go/types method-set scan sees promoted spec()
// methods that a receiver scan of the declarations would miss.
func TestEveryAdapterIsDriftChecked(t *testing.T) {
	fset := token.NewFileSet()
	pk, err := parser.ParseDir(fset, ".", func(fi fs.FileInfo) bool { return !strings.HasSuffix(fi.Name(), "_test.go") }, 0)
	if err != nil {
		t.Fatal(err)
	}
	var files []*ast.File
	for _, p := range pk {
		for _, f := range p.Files {
			files = append(files, f)
		}
	}
	pkg, err := (&types.Config{Importer: importer.ForCompiler(fset, "source", nil)}).Check("ai", fset, files, nil)
	if err != nil {
		t.Fatal(err)
	}
	iface, ok := pkg.Scope().Lookup("provider").Type().Underlying().(*types.Interface)
	if !ok {
		t.Fatal("provider is not an interface")
	}
	var got, want []string
	for _, n := range pkg.Scope().Names() {
		tn, ok := pkg.Scope().Lookup(n).(*types.TypeName)
		if !ok || types.IsInterface(tn.Type()) {
			continue
		}
		if types.Implements(tn.Type(), iface) || types.Implements(types.NewPointer(tn.Type()), iface) {
			got = append(got, n)
		}
	}
	for n := range adapterTable() {
		want = append(want, n)
	}
	sort.Strings(got)
	sort.Strings(want)
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("provider implementations %v differ from adapterTable %v: add the new adapter to adapterTable", got, want)
	}
}

// undeclared implements both methods but declares nothing: the Service
// gate (the declaration), not the method set, must refuse it.
type undeclared struct{}

func (undeclared) spec() adapterSpec { return adapterSpec{} }
func (undeclared) identify([]byte, string, []CatalogItem, []RefImage) (*IdentifyResult, error) {
	return &IdentifyResult{}, nil
}
func (undeclared) ask(string, string, []AskTool, time.Time) (string, error) { return "x", nil }

func TestServiceRefusesUndeclaredCapability(t *testing.T) {
	s := &Service{p: undeclared{}, enabled: true}
	if _, err := s.Identify([]byte{1}, "image/jpeg", nil, nil); err == nil || err.Error() != "identify not supported by this ai provider" {
		t.Errorf("Identify err = %v", err)
	}
	if _, err := s.Ask("q", ShopContext{}, nil); err == nil || err.Error() != "ask not supported by this ai provider" {
		t.Errorf("Ask err = %v", err)
	}
}

// An enabled Service without a provider answers false, never panics.
func TestCapabilityNilProvider(t *testing.T) {
	s := &Service{enabled: true}
	for _, c := range allCapabilities {
		if s.Can(c) {
			t.Errorf("Can(%s) = true", c)
		}
	}
	if s.Hosted() || s.CanAsk() || s.UsesReferenceImages() {
		t.Error("Hosted/CanAsk/UsesReferenceImages must be false")
	}
}

// outsider declares a capability that is not in allCapabilities.
type outsider struct{}

func (outsider) spec() adapterSpec {
	return adapterSpec{caps: []Capability{"realtime"}}
}

func TestDriftCheckFlagsUnlistedCapability(t *testing.T) {
	if len(driftErrors(outsider{})) == 0 {
		t.Error("a declared capability missing from allCapabilities went unflagged")
	}
}

type liarAsk struct{}

func (liarAsk) spec() adapterSpec {
	return adapterSpec{caps: []Capability{CapabilityAsk}}
}

type hiddenAsk struct{}

func (hiddenAsk) spec() adapterSpec {
	return adapterSpec{caps: []Capability{CapabilityIdentify}}
}
func (hiddenAsk) identify([]byte, string, []CatalogItem, []RefImage) (*IdentifyResult, error) {
	return nil, nil
}
func (hiddenAsk) ask(string, string, []AskTool, time.Time) (string, error) { return "", nil }

type declaresGenerate struct{}

func (declaresGenerate) spec() adapterSpec {
	return adapterSpec{caps: []Capability{CapabilityIdentify, CapabilityGenerate}}
}
func (declaresGenerate) identify([]byte, string, []CatalogItem, []RefImage) (*IdentifyResult, error) {
	return nil, nil
}

// The drift check itself must fail on lies, or it proves nothing.
func TestDriftCheckCatchesLies(t *testing.T) {
	for name, p := range map[string]provider{
		"declares ask without a method":          liarAsk{},
		"has ask method without declaring":       hiddenAsk{},
		"declares a capability without contract": declaresGenerate{},
	} {
		if len(driftErrors(p)) == 0 {
			t.Errorf("%s: drift check reported nothing", name)
		}
	}
}

func TestCapabilityMatrix(t *testing.T) {
	cases := []struct {
		name         string
		cfg          Config
		hosted, refs bool
	}{
		{"ollama", Config{Provider: "ollama", Endpoint: "http://x"}, false, false},
		{"openai_compatible", Config{Provider: "openai_compatible", Endpoint: "http://x"}, false, false},
		{"openai", Config{Provider: "openai", APIKey: "k"}, true, true},
		{"claude", Config{Provider: "claude", APIKey: "k"}, true, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := New(c.cfg)
			if !s.Enabled() {
				t.Fatal("not enabled")
			}
			if !s.Can(CapabilityIdentify) || !s.Can(CapabilityAsk) || !s.CanAsk() {
				t.Error("must serve identify and ask")
			}
			if s.Hosted() != c.hosted {
				t.Errorf("Hosted = %v, want %v", s.Hosted(), c.hosted)
			}
			if s.UsesReferenceImages() != c.refs {
				t.Errorf("UsesReferenceImages = %v, want %v", s.UsesReferenceImages(), c.refs)
			}
			for _, cp := range []Capability{CapabilityGenerate, CapabilityImage, CapabilitySpeechToText, CapabilityTextToSpeech} {
				if s.Can(cp) {
					t.Errorf("Can(%s) must be false today", cp)
				}
			}
		})
	}
}

func TestCapabilityDisabled(t *testing.T) {
	var nilSvc *Service
	for name, s := range map[string]*Service{
		"nil":           nilSvc,
		"zero":          {},
		"claude no key": New(Config{Provider: "claude"}),
		"unknown":       New(Config{Provider: "bogus"}),
	} {
		for _, c := range allCapabilities {
			if s.Can(c) {
				t.Errorf("%s: Can(%s) = true", name, c)
			}
		}
		if s.Hosted() || s.CanAsk() || s.UsesReferenceImages() {
			t.Errorf("%s: Hosted/CanAsk/UsesReferenceImages must be false", name)
		}
	}
}
