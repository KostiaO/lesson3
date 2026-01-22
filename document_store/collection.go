package document_store

type CollectionConfig struct {
	PrimaryKey string
}

type Collection struct {
	CollectionConfig
	data map[string]*Document
}

func (s *Collection) Put(doc Document) {
	keyField, ok := doc.Fields[s.PrimaryKey]

	if !ok {
		return
	}

	if keyField.Type != DocumentFieldTypeString {
		return
	}

	if newDocKey, isString := keyField.Value.(string); isString {
		s.data[newDocKey] = &doc
	}

}

func (s *Collection) Get(key string) (*Document, bool) {
	document, ok := s.data[key]

	return document, ok
}

func (s *Collection) Delete(key string) bool {
	_, ok := s.data[key]

	if !ok {
		return false
	}

	delete(s.data, key)

	return true
}

func (s *Collection) List() []Document {
	listOfDocuments := make([]Document, 0, len(s.data))

	for _, doc := range s.data {
		listOfDocuments = append(listOfDocuments, *doc)
	}

	return listOfDocuments
}
