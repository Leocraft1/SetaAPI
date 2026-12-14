package model

type Assignment struct {
	VehicleTable string `db:"vehicle_table" json:"vehicle_table"`
	Vehicle      string `db:"vehicle" json:"vehicle"`
	IsGPS        bool   `db:"is_GPS" json:"is_GPS"`
	AddedBy      string `db:"added_by" json:"added_by"`
}

type CreateAssignmentRequest struct {
	VehicleTable string `json:"vehicle_table"`
	Vehicle      int    `json:"vehicle"`
	AddedBy      string `json:"added_by"`
}

type DeleteAssignmentRequest struct {
	VehicleTable string `json:"vehicle_table"`
}
