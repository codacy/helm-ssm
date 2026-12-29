package hssm

import (
	"io/ioutil"
	"syscall"
	"testing"
	"text/template"

	"github.com/Masterminds/sprig"
)

func createTempFile() (string, error) {
	file, err := ioutil.TempFile("", "")
	if err != nil {
		return "", err
	}
	return file.Name(), nil
}

func TestExecuteTemplate(t *testing.T) {
	templateContent := "example: {{ and true false }}"
	expectedOutput := "example: false"
	t.Logf("Template with content: %s , should out put a file with content: %s", templateContent, expectedOutput)

	templateFilePath, err := createTempFile()
	if err != nil {
		panic(err)
	}
	defer syscall.Unlink(templateFilePath)
	ioutil.WriteFile(templateFilePath, []byte(templateContent), 0644)
	content, _ := ExecuteTemplate(templateFilePath, template.FuncMap{}, false)
	if content != expectedOutput {
		t.Errorf("Expected content \"%s\". Got \"%s\"", expectedOutput, content)
	}
}

func TestCleanTemplate(t *testing.T) {
	templateContent := "example: {{ssm \"foo\" | quote | indent 8}}"
	expectedOutput := "example: "
	t.Logf("Template with content: %s , should out put a file with content: %s", templateContent, expectedOutput)

	templateFilePath, err := createTempFile()
	if err != nil {
		panic(err)
	}
	defer syscall.Unlink(templateFilePath)
	ioutil.WriteFile(templateFilePath, []byte(templateContent), 0644)
	cleanFuncMap := GetFuncMap("DUMMY", "", true, "")
	content, _ := ExecuteTemplate(templateFilePath, cleanFuncMap, false)
	if content != expectedOutput {
		t.Errorf("Expected content \"%s\". Got \"%s\"", expectedOutput, content)
	}
}

func TestCleanAndTagTemplate(t *testing.T) {
	templateContent := "example: {{ssm \"foo\" | quote | indent 8}}"
	cleanTag := "CLEANED_BY_HELM_SSM"
	expectedOutput := "example: " + cleanTag
	t.Logf("Template with content: %s , should out put a file with content: %s", templateContent, expectedOutput)

	templateFilePath, err := createTempFile()
	if err != nil {
		panic(err)
	}
	defer syscall.Unlink(templateFilePath)
	ioutil.WriteFile(templateFilePath, []byte(templateContent), 0644)
	cleanFuncMap := GetFuncMap("DUMMY", "", true, cleanTag)
	content, _ := ExecuteTemplate(templateFilePath, cleanFuncMap, false)
	if content != expectedOutput {
		t.Errorf("Expected content \"%s\". Got \"%s\"", expectedOutput, content)
	}
}

func TestWriteFile(t *testing.T) {
	templateContent := "write_file_example: true"
	expectedOutput := "write_file_example: true"
	t.Logf("Template with content: %s , should out put a file with content: %s", templateContent, expectedOutput)

	templateFilePath, err := createTempFile()
	if err != nil {
		panic(err)
	}
	WriteFile(templateFilePath, templateContent)
	fileContent, err := ioutil.ReadFile(templateFilePath)
	if err != nil {
		panic(err)
	}
	content := string(fileContent)
	if content != expectedOutput {
		t.Errorf("Expected file with content \"%s\". Got \"%s\"", expectedOutput, content)
	}
}
func TestFailExecuteTemplate(t *testing.T) {
	t.Logf("Non existing template should return \"no such file or directory\" error.")
	_, err := ExecuteTemplate("", template.FuncMap{}, false)
	if err == nil {
		t.Error("Should fail with \"no such file or directory\"")
	}
}

func TestSsmFunctionExistsInFuncMap(t *testing.T) {
	t.Logf("\"ssm\" function should exist in function map.")
	funcMap := GetFuncMap("", "", false, "")
	keys := make([]string, len(funcMap))
	for k := range funcMap {
		keys = append(keys, k)
	}
	if _, exists := funcMap["ssm"]; !exists {
		t.Errorf("Expected \"ssm\" function in function map. Got the following functions: %s", keys)
	}
}

func TestSprigFunctionsExistInFuncMap(t *testing.T) {
	t.Logf("\"quote\" function (from sprig) should exist in function map.")
	funcMap := GetFuncMap("", "", false, "")
	keys := make([]string, len(funcMap))
	for k := range funcMap {
		keys = append(keys, k)
	}

	if _, exists := funcMap["quote"]; !exists {
		t.Errorf("Expected \"quote\" function in function map. Got the following functions: %s", keys)
	}

	t.Logf("number of functions in function map minus custom functions should match those in sprig")
	if len(funcMap)-1 != len(sprig.GenericFuncMap()) {
		t.Errorf("Expected function map to include all sprig functions. Got the following functions: %s", keys)
	}
}

func TestResolveSSMParameter(t *testing.T) {
	t.Logf("TODO")
}

func TestHandleOptions(t *testing.T) {
	t.Logf("TODO")
}

func TestExecuteTemplatePreservesHelmExpressions(t *testing.T) {
	templateContent := `clients:
  - alpha
  - beta
env:
  - name: REX_TENANTS
    value: '{{ $.Values.clients | join " " }}'
  - name: OTHER
    value: '{{ .Values.other }}'
`
	expectedOutput := templateContent

	templateFilePath, err := createTempFile()
	if err != nil {
		t.Fatal(err)
	}
	defer syscall.Unlink(templateFilePath)
	if err := ioutil.WriteFile(templateFilePath, []byte(templateContent), 0644); err != nil {
		t.Fatal(err)
	}

	content, err := ExecuteTemplate(templateFilePath, GetFuncMap("DUMMY", "", false, ""), false)
	if err != nil {
		t.Fatalf("ExecuteTemplate returned unexpected error: %v", err)
	}
	if content != expectedOutput {
		t.Errorf("Expected content %q, got %q", expectedOutput, content)
	}
}
