package services

import (
	"ObjectStorage/model/storage"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func HandleUpload(w http.ResponseWriter, r *http.Request, store *storage.Storage) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method unsupported", http.StatusMethodNotAllowed)
		return
	}

	key := r.PathValue("key")

	data, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Data read error", http.StatusInternalServerError)
		return
	}

	store.Save(key, data)

	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Object %s saved successfully", key)
}

func HandleDownload(w http.ResponseWriter, r *http.Request, store *storage.Storage) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method unsupported", http.StatusMethodNotAllowed)
		return
	}

	key := r.PathValue("key")

	data, exists := store.Load(key)
	if !exists {
		http.Error(w, "Object not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write(data)
}

func HandleList(w http.ResponseWriter, r *http.Request, store *storage.Storage) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method unsupported", http.StatusMethodNotAllowed)
		return
	}
	
	keys := store.GetKeys()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(keys)
}