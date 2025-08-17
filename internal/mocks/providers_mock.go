package mocks

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"strconv"
)

type Servers struct {
	Alpha, Beta, Gamma *http.Server
}

func round2(f float64) float64 { return math.Round(f*100) / 100 }

func Start(alphaAddr, betaAddr, gammaAddr string) *Servers {
	alphaMux := http.NewServeMux()
	alphaMux.HandleFunc("/quote", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			From     string  `json:"from"`
			To       string  `json:"to"`
			KG       float64 `json:"kg"`
			Size     [3]int  `json:"size"`
			Priority string  `json:"priority"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		base := 4.0 + 0.6*in.KG + float64(in.Size[0]+in.Size[1]+in.Size[2])/120.0
		if in.Priority == "exp" { base *= 1.2 }
		eta := 3
		if in.Priority == "exp" { eta = 2 }
		_ = json.NewEncoder(w).Encode(map[string]any{
			"price":    round2(base),
			"eta_days": eta,
			"ccy":      "EUR",
		})
	})
	alphaSrv := &http.Server{Addr: alphaAddr, Handler: alphaMux}
	go func() { log.Println("mock alpha on", alphaAddr); _ = alphaSrv.ListenAndServe() }()

	betaMux := http.NewServeMux()
	betaMux.HandleFunc("/q", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		kg, _ := strconv.ParseFloat(q.Get("kg"), 64)
		l, _ := strconv.Atoi(q.Get("l"))
		wcm, _ := strconv.Atoi(q.Get("w"))
		h, _ := strconv.Atoi(q.Get("h"))
		prio := q.Get("prio")
		base := 4.5 + 0.55*kg + float64(l+wcm+h)/140.0
		if prio == "express" { base *= 1.15 }
		eta := 3
		if prio == "express" { eta = 2 }
		_ = json.NewEncoder(w).Encode(map[string]any{
			"amount":        fmt.Sprintf("%.2f", round2(base)),
			"delivery_days": eta,
		})
	})
	betaSrv := &http.Server{Addr: betaAddr, Handler: betaMux}
	go func() { log.Println("mock beta on", betaAddr); _ = betaSrv.ListenAndServe() }()

	gammaMux := http.NewServeMux()
	gammaMux.HandleFunc("/calc", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Source string         `json:"source"`
			Dest   string         `json:"dest"`
			Weight int            `json:"weight_g"`
			Dim    map[string]int `json:"dim"`
			Speed  string         `json:"speed"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		kg := float64(in.Weight) / 1000.0
		base := 4.8 + 0.5*kg + float64(in.Dim["l"]+in.Dim["w"]+in.Dim["h"])/150.0
		if in.Speed == "express" { base *= 1.25 }
		etaMin, etaMax := 2, 3
		if in.Speed == "standard" { etaMin, etaMax = 3, 4 }
		_ = json.NewEncoder(w).Encode(map[string]any{
			"price_cents": int(round2(base)*100.0 + 0.5),
			"eta": map[string]int{"min": etaMin, "max": etaMax},
		})
	})
	gammaSrv := &http.Server{Addr: gammaAddr, Handler: gammaMux}
	go func() { log.Println("mock gamma on", gammaAddr); _ = gammaSrv.ListenAndServe() }()

	return &Servers{Alpha: alphaSrv, Beta: betaSrv, Gamma: gammaSrv}
}

