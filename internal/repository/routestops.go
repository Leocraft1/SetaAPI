package repository

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"setaapi/internal/model"
	"slices"
)

type routeStopRow struct {
	RC     string `db:"rc"`
	Name   string `db:"nome_fermata"`
	Code   string `db:"codice_fermata"`
	Order  int32  `db:"order"`
	IsLast bool   `db:"is_last"`
}

func GetRouteStops(rc string) model.RouteStops {
	var result []model.RouteStop
	err := DB_CONTENT.Select(&result, "SELECT nome_fermata, codice_fermata, is_last FROM routestops WHERE rc = ? ORDER BY `order`", rc)
	if err != nil {
		fmt.Println("[GetRouteByRCStops] Errore di lettura db:", err)
	}
	var results model.RouteStops
	route := GetRouteByRC(rc)
	results.Still_exists = route.Still_exists
	results.Stops = result
	return results
}

func UpdateRouteStops(ctx context.Context) error {
	var routeCodes []string
	if err := DB_CONTENT.SelectContext(ctx, &routeCodes, "SELECT DISTINCT rc FROM routes WHERE still_exists = 1"); err != nil {
		return fmt.Errorf("Lettura dei percorsi attivi: %w", err)
	}

	var failures []error
	for _, rc := range routeCodes {
		if err := ctx.Err(); err != nil {
			return errors.Join(append(failures, err)...)
		}
		stops, err := fetchRouteStops(ctx, rc)
		if err == nil {
			err = replaceRouteStops(ctx, rc, stops)
		}
		if err != nil {
			failures = append(failures, fmt.Errorf("percorso %q: %w", rc, err))
		}
	}

	// I percorsi inattivi sono ancora in routes e conservano le proprie fermate.
	_, err := DB_CONTENT.ExecContext(ctx, `
		DELETE rs FROM routestops AS rs
		LEFT JOIN routes AS r ON r.rc = rs.rc 
		WHERE r.rc IS NULL
	`)
	if err != nil {
		failures = append(failures, fmt.Errorf("Eliminazione delle fermate dei percorsi rimossi: %w", err))
	}
	return errors.Join(failures...)
}

func fetchRouteStops(ctx context.Context, rc string) ([]routeStopRow, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, RoutestopsBaseUrl+url.PathEscape(rc), nil)
	if err != nil {
		return nil, err
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("risposta SETA: HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var waypoints struct {
		Features []struct {
			Properties struct {
				Name   *string `json:"desc"`
				Code   *string `json:"code"`
				Order  *int32  `json:"seq"`
				IsLast *bool   `json:"islast"`
			} `json:"properties"`
		} `json:"features"`
	}
	if err := json.Unmarshal(body, &waypoints); err != nil {
		return nil, fmt.Errorf("Risposta SETA non valida: %w", err)
	}
	if waypoints.Features == nil {
		return nil, errors.New("Risposta SETA priva di features")
	}

	stops := make([]routeStopRow, 0, len(waypoints.Features))
	for i, feature := range waypoints.Features {
		stop := feature.Properties
		if stop.Name == nil || stop.Code == nil || *stop.Code == "" || stop.Order == nil || stop.IsLast == nil {
			return nil, fmt.Errorf("Dati della fermata incompleti nella feature %d", i)
		}
		stops = append(stops, routeStopRow{RC: rc, Name: *stop.Name, Code: *stop.Code, Order: *stop.Order, IsLast: *stop.IsLast})
	}
	// La chiave primaria ammette un solo passaggio per codice: conserva l'ultimo in sequenza.
	slices.SortStableFunc(stops, func(a, b routeStopRow) int { return cmp.Compare(a.Order, b.Order) })
	return stops, nil
}

func replaceRouteStops(ctx context.Context, rc string, stops []routeStopRow) error {
	tx, err := DB_CONTENT.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Ricontrolla lo stato dopo la richiesta HTTP e blocca la riga fino al commit.
	err = tx.QueryRowContext(ctx, "SELECT 1 FROM routes WHERE rc = ? AND still_exists = 1 FOR UPDATE", rc).Scan(new(int))
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM routestops WHERE rc = ?", rc); err != nil {
		return err
	}
	if len(stops) > 0 {
		_, err := tx.NamedExecContext(ctx, "INSERT INTO routestops (rc, nome_fermata, codice_fermata, `order`, is_last) "+
			"VALUES (:rc, :nome_fermata, :codice_fermata, :order, :is_last) "+
			"ON DUPLICATE KEY UPDATE nome_fermata = VALUES(nome_fermata), `order` = VALUES(`order`), is_last = VALUES(is_last)", stops)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}
