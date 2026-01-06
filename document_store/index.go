package document_store

type DocumentFieldType string

const (
	DocumentFieldTypeString DocumentFieldType = "string"
	DocumentFieldTypeNumber DocumentFieldType = "number"
	DocumentFieldTypeBool   DocumentFieldType = "bool"
	DocumentFieldTypeArray  DocumentFieldType = "array"
	DocumentFieldTypeObject DocumentFieldType = "object"
)

type DocumentField struct {
	Type  DocumentFieldType
	Value interface{}
}

type Document struct {
	Fields map[string]DocumentField
}

var documents = map[string]*Document{}

func Put(doc *Document) {
	if doc == nil {
		return
	}

	keyField, ok := doc.Fields["key"]

	if !ok {
		return
	}

	if keyField.Type != DocumentFieldTypeString {
		return
	}

	keyValue, isString := keyField.Value.(string)

	if !isString {
		return
	}

	documents[keyValue] = doc
}

func Get(key string) (*Document, bool) {
	doc, ok := documents[key]

	return doc, ok
}

func Delete(key string) bool {
	if _, ok := documents[key]; !ok {
		return false
	}

	delete(documents, key)

	return true
}

func List() []*Document {
	docList := make([]*Document, 0, len(documents))

	for _, doc := range documents {
		docList = append(docList, doc)
	}

	return docList
}
