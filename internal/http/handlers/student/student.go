package student

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/nikhilranpise/students-api-go/internal/types"
	response "github.com/nikhilranpise/students-api-go/internal/utils"
)

func New() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		var student types.Student

		err := json.NewDecoder(r.Body).Decode(&student)
		if errors.Is(err, io.EOF) {
			response.WrtiteJson(w, http.StatusBadRequest, response.GeneralError(err))
			return
		}

		slog.Info("creating a student")

		response.WrtiteJson(w, http.StatusCreated, map[string]string{"status": "success"})
	}
}
