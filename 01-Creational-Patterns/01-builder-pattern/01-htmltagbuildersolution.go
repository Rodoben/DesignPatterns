package main

import (
	"fmt"
	"strings"
)

const (
	indentSize = 2
)

func NewHtmlBuilder(rootName string) *HtmlBuilder {
	b := HtmlBuilder{rootName, HtmlElement{
		rootName, "", []HtmlElement{},
	}}

	return &b
}

type HtmlElement struct {
	name, text string
	elements   []HtmlElement
}

func (e *HtmlElement) String() string {
	return e.string(0)
}

func (e *HtmlElement) string(indent int) string {
	sb := strings.Builder{}
	i := strings.Repeat(" ", indentSize*indent)
	sb.WriteString(fmt.Sprintf("%s<%s>\n",
		i, e.name))
	if len(e.text) > 0 {
		sb.WriteString(strings.Repeat(" ",
			indentSize*(indent+1)))
		sb.WriteString(e.text)
		sb.WriteString("\n")
	}

	for _, el := range e.elements {
		sb.WriteString(el.string(indent + 1))
	}
	sb.WriteString(fmt.Sprintf("%s</%s>\n",
		i, e.name))
	return sb.String()
}

type HtmlBuilder struct {
	rootName string
	root     HtmlElement
}

func (b *HtmlBuilder) AddChild(childName, childText string) {
	e := HtmlElement{childName, childText, []HtmlElement{}}
	b.root.elements = append(b.root.elements, e)
}
func (b *HtmlBuilder) AddChildFluent(childName, childText string) *HtmlBuilder {
	e := HtmlElement{childName, childText, []HtmlElement{}}
	b.root.elements = append(b.root.elements, e)
	return b
}

func (b *HtmlBuilder) String() string {
	return b.root.String()
}

func main() {

	htmltag := NewHtmlBuilder("ul")
	htmltag.AddChild("li", "Hello")
	htmltag.AddChild("li", "world")
	fmt.Println(htmltag.String())

	htmltag1 := NewHtmlBuilder("ul")
	htmltag1.AddChildFluent("li", "Hello").AddChildFluent("li", "world")
	fmt.Println(htmltag1.String())

	htmltag2 := NewHtmlBuilder("ol")
	htmltag2.AddChildFluent("li", "ronald").AddChildFluent("li", "benjamin")
	fmt.Println(htmltag2.String())
}
