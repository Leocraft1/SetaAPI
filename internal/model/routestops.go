package model

type RouteStops struct {
	Still_exists bool        `json:"still_exists"`
	Stops        []RouteStop `json:"stops"`
}

type RouteStop struct {
	Code    string `db:"codice_fermata" json:"code"`
	Name    string `db:"nome_fermata" json:"name"`
	Is_last bool   `db:"is_last" json:"is_last"`
}

type RouteStopRow struct {
	RC     string `db:"rc"`
	Name   string `db:"nome_fermata"`
	Code   string `db:"codice_fermata"`
	Order  int32  `db:"order"`
	IsLast bool   `db:"is_last"`
}