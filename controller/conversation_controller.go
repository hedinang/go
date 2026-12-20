package controller

import (
	"encoding/json"
	"errors"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"io"
	"net/http"
	"x/service"
)

func RegisterConversations(mux *http.ServeMux, s *service.ConversationService) {
	mux.HandleFunc("POST /conversations", func(w http.ResponseWriter, r *http.Request) {
		var in service.CreateConversation
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
		dec.DisallowUnknownFields()
		if dec.Decode(&in) != nil || dec.Decode(new(any)) != io.EOF {
			writeError(w, 400, "invalid JSON body")
			return
		}
		c, err := s.Create(r.Context(), in)
		if errors.Is(err, service.ErrInvalidConversation) {
			writeError(w, 400, err.Error())
			return
		}
		if err != nil {
			writeError(w, 500, "cannot create conversation")
			return
		}
		writeJSON(w, 201, c)
	})
	mux.HandleFunc("GET /conversations/{id}", func(w http.ResponseWriter, r *http.Request) {
		c, err := s.GetByID(r.Context(), r.PathValue("id"))
		if errors.Is(err, mongo.ErrNoDocuments) {
			writeError(w, 404, "conversation not found")
			return
		}
		if err != nil {
			writeError(w, 500, "cannot read conversation")
			return
		}
		writeJSON(w, 200, c)
	})
}
