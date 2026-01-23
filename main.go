package main

import (
	"fmt"
	"lesson3/document_store"
)

func main() {
	store := document_store.NewStore()

	store.CreateCollection("prime", &document_store.CollectionConfig{PrimaryKey: "primary_doc"})

	if collection, ok := store.GetCollection("prime"); ok {
		documentOne := &document_store.Document{
			Fields: map[string]document_store.DocumentField{
				"primary_doc": {Type: document_store.DocumentFieldTypeString, Value: "DOC"},
				"info":        {Type: document_store.DocumentFieldTypeString, Value: "Info"},
			},
		}

		documentTwo := &document_store.Document{
			Fields: map[string]document_store.DocumentField{
				"not_matched_config": {Type: document_store.DocumentFieldTypeString, Value: "INDEX"},
				"info":               {Type: document_store.DocumentFieldTypeString, Value: "InfoNum"},
			},
		}

		collection.Put(*documentOne)

		collection.Put(*documentTwo)

		// Only 1 record map
		fmt.Println("Only one document stored in this collection: ")
		fmt.Println(collection.List())

		// Get
		if foundDoc, isDocExist := collection.Get("DOC"); isDocExist {
			fmt.Println("Document by primary key from collection config DOC: ")
			fmt.Println(foundDoc)
		}

		// Delete
		if isDeleted := collection.Delete("DOC"); isDeleted {
			fmt.Println("Document deleted from collection by key DOC")
		}

		fmt.Println("Collection is empty now:")
		fmt.Println(len(collection.List()))

		// Delete collection from store
		if isCollectionDeleted := store.DeleteCollection("prime"); isCollectionDeleted {
			fmt.Println("Collection deleted from store:")
			fmt.Println(len(store.Storage))
		}
	}
}
