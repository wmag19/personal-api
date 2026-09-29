package api

import (
	"database/sql"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/wmag19/personal-api/cmd/db"
	"github.com/wmag19/personal-api/cmd/models"
)

func (s *Server) HandlerNewMetric(w http.ResponseWriter, r *http.Request) {

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) //1MB
	defer r.Body.Close()

	var requestMetric models.Metric
	dec := json.NewDecoder(r.Body)
	err := dec.Decode(&requestMetric)
	if err == io.EOF {
		http.Error(w, "no request body given", http.StatusBadRequest)
		log.Printf("error decoding JSON body: %v", err)
		return
	}
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		log.Printf("Error decoding JSON body: %v", err)
		return
	}
	var date time.Time
	if requestMetric.RecordDate.Time.IsZero() {
		now := time.Now().UTC()
		date = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	} else {
		date = requestMetric.RecordDate.Time
	}

	//TODO: Add Date now if

	createParams := db.CreateEntryParams{
		RecordDate:   date,
		WeightKg:     sql.NullInt32{Int32: int32(requestMetric.Weight), Valid: true},
		MuscleMassKg: sql.NullInt32{Int32: int32(requestMetric.MuscleMass), Valid: true},
		Steps:        sql.NullInt32{Int32: int32(requestMetric.Steps), Valid: true},
		SleepScore:   sql.NullInt16{Int16: int16(requestMetric.SleepScore), Valid: true},
	}
	dbMetric, err := s.Store.CreateEntry(r.Context(), createParams)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		log.Println(err)
		return

	}
	responseMetric := models.Metric{
		RecordDate: models.Date{Time: dbMetric.RecordDate},
		Weight:     int(dbMetric.WeightKg.Int32),
		MuscleMass: int(dbMetric.MuscleMassKg.Int32),
		Steps:      int(dbMetric.Steps.Int32),
		SleepScore: int(dbMetric.SleepScore.Int16),
		CreatedAt:  dbMetric.CreatedAt,
	}

	responseBody, err := json.Marshal(responseMetric)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		log.Println(err)
		return
	}
	//Marshall to JSON and write the response back
	w.Write(responseBody)
	w.WriteHeader(http.StatusOK)
}

func requestMetricToDbMetric(m models.Metric) db.CreateEntryParams {
	var dbParams db.CreateEntryParams

	switch { //Cleanup - this isn't great
	case m.Steps == 0:
		dbParams.Steps.Valid = false
	case m.Weight == 0:
		dbParams.WeightKg.Valid = false
	case m.SleepScore == 0:
		dbParams.SleepScore.Valid = false
	case m.MuscleMass == 0:
		dbParams.MuscleMassKg.Valid = false
	}

	return dbParams
}
