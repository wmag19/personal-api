package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/wmag19/personal-api/cmd/db"
	"github.com/wmag19/personal-api/cmd/models"
)

type TestCase struct {
	TestName       string
	Payload        models.Metric
	ExpectedReturn string
	ExpectedErr    error
}

type mockStore struct {
	// you can add fields here to assert calls, capture args, return errors, etc.
	lastParams db.CreateEntryParams
}

func (m *mockStore) CreateEntry(ctx context.Context, arg db.CreateEntryParams) (db.Metric, error) {
	m.lastParams = arg
	// Return a db.Metric that mirrors the input params (for assertions)
	return db.Metric{
		RecordDate:   arg.RecordDate,
		WeightKg:     arg.WeightKg,
		MuscleMassKg: arg.MuscleMassKg,
		Steps:        arg.Steps,
		SleepScore:   arg.SleepScore,
	}, nil
}

func TestHandlerNewMetric(t *testing.T) {
	payload := TestCase{TestName: "Log entry for weight, musclemass,steps and sleep score. Date not given", Payload: models.NewMetric(
		70, 20, 700, 82), ExpectedReturn: "", ExpectedErr: nil}

	body, err := json.Marshal(payload.Payload)
	if err != nil {
		t.Error(err)
	}

	mock := &mockStore{}
	srv := NewServer(mock)
	server := httptest.NewServer(http.HandlerFunc(srv.HandlerNewMetric))
	resp, err := http.Post(server.URL, "application/json", bytes.NewReader(body))

	if err != nil {
		t.Error(err)
	}
	if resp.StatusCode != 200 {
		t.Errorf("wanted 200 got %d", resp.StatusCode)
	}
	//expected := "Healthy"
	dbMetric, err := mock.CreateEntry(context.Background(), mock.lastParams)

	// b, err := io.ReadAll(resp.Body)
	// if err != nil {
	// 	t.Error(err)
	// }
	fmt.Println(dbMetric.MuscleMassKg)
	// if string(b) != "Healthy" {
	// 	t.Errorf("invalid response %s wanted %s", b, expected)
	// }

	// payload := TestCase{TestName: "Log entry for weight, musclemass,steps and sleep score. Date given overly specific",Payload: models.NewMetric(
	// 	time.Now(),

	// ),Expected: "",

}
