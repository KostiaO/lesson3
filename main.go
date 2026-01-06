package main

import "lesson3/document_store"

func main() {
	documentOne := &document_store.Document{
		Fields: map[string]document_store.DocumentField{
			"key":  {Type: document_store.DocumentFieldTypeString, Value: "DOC"},
			"info": {Type: document_store.DocumentFieldTypeString, Value: "Info"},
		},
	}

	document_store.Put(documentOne)
}
