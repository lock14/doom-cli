package repolint

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lock14/doom-cli/internal/catalog"
)

func writeTestHygieneFixture(t *testing.T, root, rel, content string) {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", full, err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", full, err)
	}
}

func runLintTestHygiene(t *testing.T, rel, content string) []catalog.Diagnostic {
	t.Helper()
	root := t.TempDir()
	writeTestHygieneFixture(t, root, rel, content)
	var diags []catalog.Diagnostic
	lintTestHygiene(root, func(where, format string, a ...any) {
		diags = append(diags, catalog.Diagnostic{
			Path:     where,
			Severity: "error",
			Message:  fmt.Sprintf(format, a...),
		})
	})
	return diags
}

func assertHasDiagStr(t *testing.T, diags []catalog.Diagnostic, substr string) {
	t.Helper()
	for _, d := range diags {
		if strings.Contains(d.String(), substr) {
			return
		}
	}
	t.Fatalf("expected diagnostic containing %q, got:\n%v", substr, diags)
}

func assertNoDiagRule(t *testing.T, diags []catalog.Diagnostic, rule string) {
	t.Helper()
	for _, d := range diags {
		if strings.Contains(d.String(), "["+rule+"]") {
			t.Fatalf("unexpected diagnostic for rule %s:\n%v", rule, diags)
		}
	}
}

func TestLintTestHygieneNoAssertions(t *testing.T) {
	t.Parallel()

	bad := strings.Join([]string{
		"package sample",
		"import \"testing\"",
		"func helperNoAssert() { _ = 1 }",
		"func TestEmpty(t *testing.T) { _ = t; helperNoAssert() }",
		"func TestSkipOnly(t *testing.T) { t.Skip(\"s\") }",
		"func TestSkipfOnly(t *testing.T) { t.Skipf(\"%s\", \"s\") }",
		"func TestSkipNowOnly(t *testing.T) { t.SkipNow() }",
		"func TestEmptySubtest(t *testing.T) { t.Run(\"s\", func(t *testing.T) { _ = t }) }",
		"func TestOuterAssertEmptySub(t *testing.T) {",
		"	t.Run(\"empty\", func(t *testing.T) { _ = t })",
		"	t.Error(\"outer\")",
		"}",
		"func TestMain(m *testing.M) { _ = m }",
	}, "\n")
	diags := runLintTestHygiene(t, "pkg/a_test.go", bad)
	if len(diags) != 7 {
		t.Fatalf("expected 7 [no-assertions] diagnostics, got %d:\n%v", len(diags), diags)
	}
	for _, want := range []string{
		"TestEmpty",
		"TestSkipOnly",
		"TestSkipfOnly",
		"TestSkipNowOnly",
		"t.Run subtest",
	} {
		assertHasDiagStr(t, diags, want)
	}

	good := strings.Join([]string{
		"package sample",
		"import \"testing\"",
		"func panicHelper() { panic(\"boom\") }",
		"func assertHelper() { }",
		"func checkHelper() { }",
		"func verifyHelper() { }",
		"func mustHelper() { }",
		"func transitiveHelper(t *testing.T) { t.FailNow() }",
		"func outerHelper(t *testing.T) { transitiveHelper(t) }",
		"func TestPanic(t *testing.T) { _ = t; panicHelper() }",
		"func TestAssert(t *testing.T) { _ = t; assertHelper() }",
		"func TestCheck(t *testing.T) { _ = t; checkHelper() }",
		"func TestVerify(t *testing.T) { _ = t; verifyHelper() }",
		"func TestMust(t *testing.T) { _ = t; mustHelper() }",
		"func TestTransitive(t *testing.T) { outerHelper(t) }",
		"func TestSubtest(t *testing.T) { t.Run(\"s\", func(t *testing.T) { t.FailNow() }) }",
		"func TestSubtestHelperFunc(t *testing.T) { t.Run(\"h\", transitiveHelper) }",
		"func TestError(t *testing.T) { t.Error(\"e\") }",
		"func TestFail(t *testing.T) { t.Fail() }",
	}, "\n")
	if got := runLintTestHygiene(t, "pkg/b_test.go", good); len(got) != 0 {
		t.Fatalf("expected 0 diagnostics for valid assertion forms, got:\n%v", got)
	}
}

func TestLintTestHygieneDiscardedRecover(t *testing.T) {
	t.Parallel()

	bad := strings.Join([]string{
		"package sample",
		"import \"testing\"",
		"func TestBareRecover(t *testing.T) {",
		"	defer func() { recover() }()",
		"	t.Error(\"x\")",
		"}",
		"func TestBlankAssignRecover(t *testing.T) {",
		"	defer func() { _ = recover() }()",
		"	t.Error(\"x\")",
		"}",
	}, "\n")
	diags := runLintTestHygiene(t, "pkg/r_test.go", bad)
	if len(diags) != 2 {
		t.Fatalf("expected 2 [discarded-recover] diagnostics, got:\n%v", diags)
	}
	assertHasDiagStr(t, diags, "bare recover()")
	assertHasDiagStr(t, diags, "_ = recover()")

	good := strings.Join([]string{
		"package sample",
		"import \"testing\"",
		"func recoverWithArg(x int) int { return x }",
		"func TestCheckedRecover(t *testing.T) {",
		"	defer func() {",
		"		if r := recover(); r == nil { t.Fatal(\"expected panic\") }",
		"	}()",
		"	_ = recoverWithArg(1)",
		"	t.Log(\"ok\")",
		"}",
	}, "\n")
	if got := runLintTestHygiene(t, "pkg/rgood_test.go", good); len(got) != 0 {
		t.Fatalf("expected 0 diagnostics for checked recover, got:\n%v", got)
	}
}

func TestLintTestHygieneUnusedTableField(t *testing.T) {
	t.Parallel()

	bad := strings.Join([]string{
		"package sample",
		"import \"testing\"",
		"func TestUnused(t *testing.T) {",
		"	cases := []struct {",
		"		name string",
		"		want int",
		"		_    int",
		"	}{{name: \"a\", want: 1}}",
		"	for _, tc := range cases {",
		"		if tc.name == \"\" { t.Fatal(\"empty\") }",
		"	}",
		"}",
	}, "\n")
	diags := runLintTestHygiene(t, "pkg/u_test.go", bad)
	if len(diags) != 1 || !strings.Contains(diags[0].String(), "[unused-table-field]") ||
		!strings.Contains(diags[0].String(), `"want"`) {
		t.Fatalf("expected only unused field want, got:\n%v", diags)
	}

	good := strings.Join([]string{
		"package sample",
		"import \"testing\"",
		"func TestFixedArrayAndUsed(t *testing.T) {",
		"	fixed := [1]struct{ unused int }{{unused: 1}}",
		"	_ = fixed",
		"	cases := []struct{ name string; _ int }{{name: \"a\"}}",
		"	for _, tc := range cases {",
		"		if tc.name == \"\" { t.Fatal(\"empty\") }",
		"	}",
		"}",
	}, "\n")
	if got := runLintTestHygiene(t, "pkg/ugood_test.go", good); len(got) != 0 {
		t.Fatalf("expected 0 diagnostics for fixed array and read fields, got:\n%v", got)
	}
}

func TestLintTestHygieneFuzzRules(t *testing.T) {
	t.Parallel()

	bad := strings.Join([]string{
		"package sample",
		"import \"testing\"",
		"func FuzzBlankT(f *testing.F) {",
		"	f.Fuzz(func(_ *testing.T, s string) { _ = s })",
		"}",
		"func FuzzNamedTNoAssert(f *testing.F) {",
		"	f.Fuzz(func(t *testing.T, s string) { _ = t; _ = s })",
		"}",
		"func FuzzEarlyReturnFor(f *testing.F) {",
		"	f.Fuzz(func(t *testing.T, s string) {",
		"		for i := 0; i < len(s); i++ {",
		"			return",
		"		}",
		"		if len(s) < 0 { t.Fatal(\"impossible\") }",
		"	})",
		"}",
		"func FuzzEarlyReturnRange(f *testing.F) {",
		"	f.Fuzz(func(t *testing.T, s string) {",
		"		for range s {",
		"			return",
		"		}",
		"		if len(s) < 0 { t.Fatal(\"impossible\") }",
		"	})",
		"}",
	}, "\n")
	diags := runLintTestHygiene(t, "pkg/f_test.go", bad)
	if len(diags) != 4 {
		t.Fatalf("expected 4 fuzz diagnostics, got %d:\n%v", len(diags), diags)
	}

	good := strings.Join([]string{
		"package sample",
		"import \"testing\"",
		"func assertLen(t *testing.T, s string) {",
		"	if len(s) < 0 { t.Fatal(\"bad\") }",
		"}",
		"func FuzzHelperAssert(f *testing.F) {",
		"	f.Fuzz(func(t *testing.T, s string) { assertLen(t, s) })",
		"}",
		"func FuzzClosureReturnAndNoPostAssert(f *testing.F) {",
		"	f.Fuzz(func(t *testing.T, s string) {",
		"		for range s {",
		"			fn := func() { return }",
		"			fn()",
		"		}",
		"		if len(s) < 0 { t.Fatal(\"bad\") }",
		"		for i := 0; i < len(s); i++ {",
		"			return",
		"		}",
		"	})",
		"}",
	}, "\n")
	if got := runLintTestHygiene(t, "pkg/fgood_test.go", good); len(got) != 0 {
		t.Fatalf("expected 0 diagnostics for valid fuzz fixtures, got:\n%v", got)
	}
}

func TestLintTestHygieneVariadicAndMapLookups(t *testing.T) {
	t.Parallel()

	bad := strings.Join([]string{
		"package sample",
		"import \"testing\"",
		"func helperVariadic(vals ...int) { _ = vals }",
		"func TestVariadic(t *testing.T) {",
		"	s := []int{1, 2}",
		"	helperVariadic(s...)",
		"	if len(s) != 2 { t.Fatal(\"bad len\") }",
		"}",
		"func TestMapCompositeAndMake(t *testing.T) {",
		"	want := map[string]int{\"a\": 0}",
		"	got := make(map[string]int, 4)",
		"	for k, v := range want {",
		"		if got[k] != v { t.Fatalf(\"mismatch %s\", k) }",
		"		if v == got[k] {",
		"			t.Log(\"eq\")",
		"		} else {",
		"			if got[k] == v { t.Fatalf(\"else mismatch %s\", k) }",
		"		}",
		"	}",
		"}",
	}, "\n")
	diags := runLintTestHygiene(t, "pkg/vm_test.go", bad)
	assertHasDiagStr(t, diags, "[slice-len-after-variadic]")
	mapCount := 0
	for _, d := range diags {
		if strings.Contains(d.String(), "[unchecked-map-lookup-in-assert]") {
			mapCount++
		}
	}
	if mapCount != 2 {
		t.Fatalf("expected 2 [unchecked-map-lookup-in-assert] diagnostics, got %d:\n%v", mapCount, diags)
	}

	good := strings.Join([]string{
		"package sample",
		"import \"testing\"",
		"func helperVariadic(vals ...int) { _ = vals }",
		"func TestReassignedAndAppend(t *testing.T) {",
		"	a := []int{1}",
		"	b := []int{2}",
		"	a = append(a, b...)",
		"	if len(b) != 1 || len(a) != 2 { t.Fatal(\"bad\") }",
		"	helperVariadic(b...)",
		"	b = []int{3, 4}",
		"	if len(b) != 2 { t.Fatal(\"bad reassign\") }",
		"}",
		"func TestMapCommaOKAndSliceMake(t *testing.T) {",
		"	nums := make([]int, 2)",
		"	_ = nums",
		"	want := map[string]int{\"a\": 0}",
		"	got := make(map[string]int)",
		"	for k, v := range want {",
		"		gv, ok := got[k]",
		"		if !ok || gv != v { t.Fatalf(\"mismatch %s\", k) }",
		"	}",
		"}",
	}, "\n")
	if got := runLintTestHygiene(t, "pkg/vmgood_test.go", good); len(got) != 0 {
		t.Fatalf("expected 0 diagnostics for valid variadic/map fixtures, got:\n%v", got)
	}
}

func TestLintTestHygieneExamplesIgnoresAndSkipping(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	writeTestHygieneFixture(t, root, ".hidden/bad_test.go", "package h\nfunc TestBad() {}\n")
	writeTestHygieneFixture(t, root, "testdata/bad_test.go", "package td\nfunc TestBad() {}\n")
	writeTestHygieneFixture(t, root, "pkg/not_a_test_file.go", "package p\nfunc TestIgnored() {}\n")

	src := strings.Join([]string{
		"package sample",
		"import (",
		"	\"fmt\"",
		"	\"testing\"",
		")",
		"func ExampleMissing() {}",
		"func ExampleOrdered() {",
		"	fmt.Println(\"ok\")",
		"	// Output: ok",
		"}",
		"func ExampleUnordered() {",
		"	fmt.Println(\"ok\")",
		"	// Unordered output: ok",
		"}",
		"func ExampleOpaqueBare() {",
		"	fmt.Println(true, false)",
		"	// Output: true false",
		"}",
		"func ExampleOpaqueBoolExpr() {",
		"	fmt.Println(1 == 1)",
		"	// Output: true",
		"}",
		"func ExampleLabeledBool() {",
		"	fmt.Println(\"equal:\", 1 == 1)",
		"	// Output: equal: true",
		"}",
		"// testlint:ignore no-assertions",
		"func TestBadIgnore1(t *testing.T) { t.Fatal(\"x\") }",
		"// testlint:ignore no-assertions: ",
		"func TestBadIgnore2(t *testing.T) { t.Fatal(\"x\") }",
		"// testlint:ignore : missing rule",
		"func TestBadIgnore3(t *testing.T) { t.Fatal(\"x\") }",
		"// testlint:ignore no-assertions: valid prev-line comment",
		"func TestIgnoredPrev(t *testing.T) { _ = t }",
		"/* testlint:ignore no-assertions: block comment must not suppress */",
		"func TestIgnoredBlock(t *testing.T) { _ = t }",
		"// testlint:ignore unused-table-field: wrong rule",
		"func TestWrongIgnoreRule(t *testing.T) { _ = t }",
		"// testlint:ignore no-assertions: too far away",
		"",
		"func TestIgnoreTooFar(t *testing.T) { _ = t }",
	}, "\n")
	writeTestHygieneFixture(t, root, "pkg/ig_test.go", src)

	var diags []catalog.Diagnostic
	lintTestHygiene(root, func(where, format string, a ...any) {
		diags = append(diags, catalog.Diagnostic{
			Path:     where,
			Severity: "error",
			Message:  fmt.Sprintf(format, a...),
		})
	})

	assertHasDiagStr(t, diags, "ExampleMissing")
	assertHasDiagStr(t, diags, "ExampleOpaqueBare")
	assertHasDiagStr(t, diags, "ExampleOpaqueBoolExpr")
	assertHasDiagStr(t, diags, "TestIgnoredBlock")
	assertNoDiagRule(t, diags, "ExampleOrdered")
	assertNoDiagRule(t, diags, "ExampleUnordered")
	assertNoDiagRule(t, diags, "ExampleLabeledBool")
	assertHasDiagStr(t, diags, "TestWrongIgnoreRule")
	assertHasDiagStr(t, diags, "TestIgnoreTooFar")
	invalidCount := 0
	noAssertCount := 0
	opaqueCount := 0
	for _, d := range diags {
		s := d.String()
		if strings.Contains(s, ".hidden/") || strings.Contains(s, "testdata/") ||
			strings.Contains(s, "not_a_test_file.go") {
			t.Fatalf("unexpected diagnostic from skipped path: %s", s)
		}
		if strings.Contains(s, "TestIgnoredPrev") {
			t.Fatalf("expected valid line ignore to suppress diagnostic: %s", s)
		}
		if strings.Contains(s, "[invalid-ignore]") {
			invalidCount++
		}
		if strings.Contains(s, "[no-assertions]") {
			noAssertCount++
		}
		if strings.Contains(s, "[example-opaque-output]") {
			opaqueCount++
		}
	}
	if invalidCount != 3 {
		t.Fatalf("expected 3 [invalid-ignore] diagnostics, got %d:\n%v", invalidCount, diags)
	}
	if noAssertCount != 3 {
		t.Fatalf("expected 3 [no-assertions] diagnostics, got %d:\n%v", noAssertCount, diags)
	}
	if opaqueCount < 2 {
		t.Fatalf("expected at least 2 [example-opaque-output] diagnostics, got %d:\n%v", opaqueCount, diags)
	}
}

func TestLintTestHygieneFuzzPostAssertHelpers(t *testing.T) {
	t.Parallel()

	for _, post := range []string{"assertOK()", "checkOK()", "verifyOK()", "mustOK()"} {
		src := strings.Join([]string{
			"package sample",
			"import \"testing\"",
			"func assertOK() {}",
			"func checkOK() {}",
			"func verifyOK() {}",
			"func mustOK() {}",
			"func FuzzH(f *testing.F) {",
			"	f.Fuzz(func(t *testing.T, n int) {",
			"		for range n { return }",
			"		" + post,
			"	})",
			"}",
		}, "\n")
		diags := runLintTestHygiene(t, "pkg/h_test.go", src)
		assertHasDiagStr(t, diags, "[fuzz-early-return-before-assert]")
	}
}

func TestLintTestHygieneOpaqueOutputEdgeCases(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		in   string
		want bool
	}{
		{"", false},
		{"123:!", false},
		{"@", false},
		{"[", false},
		{"`", false},
		{"{", false},
		{"a", true},
		{"z", true},
		{"A", true},
		{"Z", true},
	} {
		if got := hasASCIILetter(tc.in); got != tc.want {
			t.Fatalf("hasASCIILetter(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}

	src := strings.Join([]string{
		"package sample",
		"import \"fmt\"",
		"func ExampleMultiLine() {",
		"	fmt.Println(\"ok\")",
		"	fmt.Println(\"done\")",
		"	// Output:",
		"	// ok",
		"	// done",
		"}",
		"func ExampleMixedOpaque() {",
		"	fmt.Println(\" \", 1 == 1)",
		"	// Output: 1 true false",
		"}",
		"func ExampleLabeledMixed() {",
		"	fmt.Println(\"A:\", 1 == 1)",
		"	// Output: a=true b=false",
		"}",
		"func ExampleSingleValue() {",
		"	fmt.Println(\"ok\", true)",
		"	// Output: ok true",
		"}",
	}, "\n")
	diags := runLintTestHygiene(t, "pkg/ex_test.go", src)
	if len(diags) != 2 {
		t.Fatalf("expected 2 [example-opaque-output] diagnostics, got %d:\n%v", len(diags), diags)
	}
	for _, d := range diags {
		if !strings.Contains(d.String(), "ExampleMixedOpaque") ||
			!strings.Contains(d.String(), "[example-opaque-output]") {
			t.Fatalf("unexpected diagnostic:\n%v", diags)
		}
	}
}
