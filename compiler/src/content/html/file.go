package html

import (
	"hudson-newey/2web/src/filesystem"

	"github.com/yosssi/gohtml"
)

type htmlCode = string

func NewHtmlFile() *HTMLFile {
	return &HTMLFile{}
}

func FromContent(content htmlCode) *HTMLFile {
	return &HTMLFile{Content: content}
}

type HTMLFile struct {
	Content htmlCode
}

func (model *HTMLFile) AddContent(contentPartial htmlCode) {
	model.Content += contentPartial
}

func (model *HTMLFile) Format() {
	model.Content = gohtml.Format(model.Content)
}

func (m *HTMLFile) WriteAssets(filePath string) {
	filesystem.WriteFile([]byte(m.Content), filePath)
}
