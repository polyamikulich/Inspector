package domain

type Info struct {
	Class       string    `json:"class"`
	Package     string    `json:"package"`
	SuperClass  string    `json:"superclass"`
	Interfaces  []string  `json:"interfaces"`
	Fields      []Field   `json:"fields"`
	Methods     []Method  `json:"methods"`
	Annotations []string  `json:"annotations"`
	Hierarchy   Hierarchy `json:"hierarchy"`
}

type Field struct {
	Name       string `json:"name"`
	Type       string `json:"type"`
	Tag        string `json:"tag,omitempty"`
	IsEmbedded bool
}

type Method struct {
	Name       string   `json:"name"`
	Params     []string `json:"params"`
	ReturnType string   `json:"returnType,omitempty"`
}

// Hierarchy - рекурсивная структура для дерева наследования
type Hierarchy map[string]Hierarchy
