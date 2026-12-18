package repository

import (
	"database/sql"
	"fmt"
	"tltui/src/domain"
)

func GetAllWorkhourDetailsFromDB() ([]domain.WorkhourDetails, error) {
	rows, err := db.Query("SELECT id, name, short_name, is_work FROM workhour_details ORDER BY id")
	if err != nil {
		return nil, fmt.Errorf("failed to query workhour details: %w", err)
	}
	defer rows.Close()

	var details []domain.WorkhourDetails
	for rows.Next() {
		var d domain.WorkhourDetails
		if err := rows.Scan(&d.ID, &d.Name, &d.ShortName, &d.IsWork); err != nil {
			return nil, fmt.Errorf("failed to scan workhour details: %w", err)
		}
		details = append(details, d)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating workhour details: %w", err)
	}

	return details, nil
}

func GetWorkhourDetailsByID(id int) (*domain.WorkhourDetails, error) {
	var d domain.WorkhourDetails
	err := db.QueryRow("SELECT id, name, short_name, is_work FROM workhour_details WHERE id = ?", id).
		Scan(&d.ID, &d.Name, &d.ShortName, &d.IsWork)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get workhour details: %w", err)
	}

	return &d, nil
}

func CreateWorkhourDetails(details domain.WorkhourDetails) error {
	_, err := db.Exec(
		"INSERT INTO workhour_details (id, name, short_name, is_work) VALUES (?, ?, ?, ?)",
		details.ID, details.Name, details.ShortName, details.IsWork,
	)
	if err != nil {
		return fmt.Errorf("failed to create workhour details: %w", err)
	}
	return nil
}

func UpdateWorkhourDetails(details domain.WorkhourDetails) error {
	result, err := db.Exec(
		"UPDATE workhour_details SET name = ?, short_name = ?, is_work = ? WHERE id = ?",
		details.Name, details.ShortName, details.IsWork, details.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update workhour details: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("workhour details not found")
	}

	return nil
}

func DeleteWorkhourDetails(id int) error {
	result, err := db.Exec("DELETE FROM workhour_details WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to delete workhour details: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("workhour details not found")
	}

	return nil
}

func SeedWorkhourDetails() error {
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM workhour_details").Scan(&count)
	if err != nil {
		return fmt.Errorf("failed to check workhour details: %w", err)
	}

	if count > 0 {
		return nil
	}

	details := fetchAllWorkhourDetails()
	for _, d := range details {
		if err := CreateWorkhourDetails(d); err != nil {
			return fmt.Errorf("failed to seed workhour details: %w", err)
		}
	}

	return nil
}

func GetWorkhourDetailsByName(name string) (*domain.WorkhourDetails, error) {
	var d domain.WorkhourDetails
	err := db.QueryRow("SELECT id, name, short_name, is_work FROM workhour_details WHERE name = ? COLLATE NOCASE ORDER BY id LIMIT 1", name).
		Scan(&d.ID, &d.Name, &d.ShortName, &d.IsWork)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get workhour details by name: %w", err)
	}

	return &d, nil
}
