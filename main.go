package main

import (
	"encoding/json"
	"fmt"
	"lesson3/document_store"
)

func main() {
	documentOne := &document_store.Document{
		Fields: map[string]document_store.DocumentField{
			"key":  {Type: document_store.DocumentFieldTypeString, Value: "DOC"},
			"info": {Type: document_store.DocumentFieldTypeString, Value: "Info"},
		},
	}

	documentTwo := &document_store.Document{
		Fields: map[string]document_store.DocumentField{
			"key":  {Type: document_store.DocumentFieldTypeNumber, Value: 5},
			"info": {Type: document_store.DocumentFieldTypeString, Value: "InfoNum"},
		},
	}

	// Put document
	document_store.Put(documentOne)

	// Get document by key
	keyDoc := "DOC"

	if fetchedDoc, ok := document_store.Get(keyDoc); ok {
		jsonMap, _ := json.Marshal(fetchedDoc)
		fmt.Println("Document by key", keyDoc, ":", string(jsonMap))
	}

	fmt.Println("Length before adding number key doc:", len(document_store.List()))

	document_store.Put(documentTwo)

	fmt.Println("Length after adding number key doc:", len(document_store.List()))

	// Delete by key
	if document_store.Delete(keyDoc) {
		fmt.Println("Document by key", keyDoc, "deleted")
	}

	fmt.Println("Length after deleting number key doc:", len(document_store.List()))
}
