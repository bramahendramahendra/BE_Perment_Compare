package models

import (
	db "api/briperment/config"
	st "api/briperment/struct"
	_ "assets/mysql"
	"fmt"
	str "strconv"
	"strings"
)

func GetQualifierDivisiAll(param map[string]interface{}) (st.KpiQualifierDivisis, int, string, error, error) {
	var Datas = st.KpiQualifierDivisis{}
	db, err := db.Default()
	if err != nil {
		return Datas, 0, "ED-004", fmt.Errorf("connection to database failed"), err
	}
	defer db.Close()

	var count int
	selectedColumn := "id_mst_divisi, kostl, kostl_tx, tahun, entry_user, entry_name, entry_time"
	sqlCount := "SELECT COUNT(1) FROM mst_setting_qualifier_divisi"
	sqlQuery := "SELECT " + selectedColumn + " FROM mst_setting_qualifier_divisi"
	sqlDetail := "SELECT a.id_kpi, a.kpi_qualifier, a.deskripsi, a.bobot_pengurang, a.parameter, a.tahun FROM mst_kpi_qualifier_overall a INNER JOIN mst_setting_qualifier_divisi_detail b ON b.id_qualifier = a.id_kpi WHERE b.kostl = ?"

	// Apply WHERE clause
	if where, ok := param["Where"].(string); ok && where != "" {
		sqlQuery += " WHERE " + where
		sqlCount += " WHERE " + where
	}

	// Apply ORDER BY clause
	if order, ok := param["Order"].(string); ok && order != "" {
		sqlQuery += " ORDER BY " + order
	} else {
		sqlQuery += " ORDER BY id_mst_divisi"
	}

	// Apply LIMIT & OFFSET for pagination
	if limitStr, ok := param["Limit"].(string); ok && limitStr != "0" && limitStr != "" {
		if pageStr, ok := param["Page"].(string); ok && pageStr != "0" && pageStr != "" {
			intPage, _ := str.Atoi(pageStr)
			intLimit, _ := str.Atoi(limitStr)
			startPage := intLimit * (intPage - 1)
			sqlQuery += " LIMIT " + str.Itoa(startPage) + ", " + limitStr
		} else {
			sqlQuery += " LIMIT 0, " + limitStr
		}
	}

	// Count total records
	if err := db.QueryRow(sqlCount).Scan(&count); err != nil {
		return Datas, 0, "ED-005", fmt.Errorf("failed to count data"), err
	}

	// Query main data
	rows, err := db.Query(sqlQuery)
	if err != nil {
		return Datas, 0, "ER-099", fmt.Errorf("failed to execute main query"), err
	}
	defer rows.Close()

	for rows.Next() {
		var each st.KpiQualifierDivisi
		if err := rows.Scan(&each.IdMstDivisi, &each.Kostl, &each.KostlTx, &each.Tahun, &each.EntryUser, &each.EntryName, &each.EntryTime); err != nil {
			return Datas, 0, "ED-006", fmt.Errorf("failed to scan main data"), err
		}

		// Query detail data
		rowsDetail, err := db.Query(sqlDetail, each.Kostl)
		if err != nil {
			return Datas, 0, "ED-007", fmt.Errorf("failed to execute detail query"), err
		}

		var qualifierDetails st.KpiQualifierOveralls
		for rowsDetail.Next() {
			var detail st.KpiQualifierOverall
			if err := rowsDetail.Scan(&detail.IdKpiQualifier, &detail.Kpi_qualifier, &detail.Deskripsi, &detail.Bobot_pengurang, &detail.Parameter, &detail.Tahun); err != nil {
				rowsDetail.Close()
				return Datas, 0, "ED-008", fmt.Errorf("failed to scan detail data"), err
			}
			qualifierDetails = append(qualifierDetails, detail)
		}
		rowsDetail.Close()

		each.DataQualifier = qualifierDetails
		Datas = append(Datas, each)
	}

	return Datas, count, "", nil, nil
}

func InsertQualifierDivisi(param map[string]interface{}) error {
	db, err := db.Default()
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	defer db.Close()

	// Safe type assertions
	kostlInput, ok := param["kostl"].(string)
	if !ok || kostlInput == "" {
		return fmt.Errorf("invalid 'kostl' parameter")
	}

	tahunInput, ok := param["tahun"].(string)
	if !ok || tahunInput == "" {
		return fmt.Errorf("invalid 'tahun' parameter")
	}

	entryUser, ok := param["entry_user"].(string)
	if !ok || entryUser == "" {
		return fmt.Errorf("invalid 'entry_user' parameter")
	}

	entryName, ok := param["entry_name"].(string)
	if !ok || entryName == "" {
		return fmt.Errorf("invalid 'entry_name' parameter")
	}

	dataQualifierRaw, ok := param["data_qualifier"].([]interface{})
	if !ok || len(dataQualifierRaw) == 0 {
		return fmt.Errorf("invalid or empty 'data_qualifier'")
	}

	// Validate kostl exists
	var kostl, kostlTx string
	err = db.QueryRow(`
		SELECT DISTINCT KOSTL, KOSTL_TX 
		FROM user 
		WHERE TIPE_UKER IN ('KP') AND KOSTL = ? 
		LIMIT 1`, kostlInput).Scan(&kostl, &kostlTx)
	if err != nil || kostl == "" {
		return fmt.Errorf("divisi tidak ditemukan")
	}

	// Prepare insert data
	valueStrings := []string{}
	valueArgs := []interface{}{}
	idQualifiers := []interface{}{}
	totalExist := 0

	for _, item := range dataQualifierRaw {
		data, ok := item.(map[string]interface{})
		if !ok {
			return fmt.Errorf("invalid qualifier item format")
		}

		idQualifier, ok := data["id_qualifier"].(string)
		if !ok || idQualifier == "" {
			return fmt.Errorf("invalid id_qualifier")
		}

		// Check for existing qualifier
		var countExist int
		err := db.QueryRow(`
			SELECT COUNT(*) 
			FROM mst_setting_qualifier_divisi_detail 
			WHERE kostl = ? AND tahun = ? AND id_qualifier = ?`,
			kostl, tahunInput, idQualifier).Scan(&countExist)
		if err != nil {
			return fmt.Errorf("failed checking existing qualifiers: %w", err)
		}

		if countExist > 0 {
			totalExist++
		}

		valueStrings = append(valueStrings, "(?, ?, ?)")
		valueArgs = append(valueArgs, idQualifier, kostl, tahunInput)
		idQualifiers = append(idQualifiers, idQualifier)
	}

	if totalExist > 0 {
		return fmt.Errorf("gagal menyimpan! divisi dan tahun sudah digunakan")
	}

	// Validate all id_qualifier exist in master table
	placeholders := strings.TrimRight(strings.Repeat("?,", len(idQualifiers)), ",")
	queryCheck := fmt.Sprintf("SELECT COUNT(*) FROM mst_kpi_qualifier_overall WHERE id_kpi IN (%s)", placeholders)

	var validCount int
	if err := db.QueryRow(queryCheck, idQualifiers...).Scan(&validCount); err != nil {
		return fmt.Errorf("failed checking qualifier validity: %w", err)
	}

	if validCount != len(idQualifiers) {
		return fmt.Errorf("gagal menyimpan! qualifier tidak valid")
	}

	// Begin transaction
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}

	// Insert master divisi
	_, err = tx.Exec(`
		INSERT INTO mst_setting_qualifier_divisi (kostl, kostl_tx, tahun, entry_user, entry_name, entry_time) 
		VALUES (?, ?, ?, ?, ?, NOW())`,
		kostl, kostlTx, param["tahun"].(string), entryUser, entryName)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to insert master divisi: %w", err)
	}

	// Insert qualifier detail
	detailInsertQuery := fmt.Sprintf(`
		INSERT INTO mst_setting_qualifier_divisi_detail (id_qualifier, kostl, tahun) 
		VALUES %s`, strings.Join(valueStrings, ","))
	_, err = tx.Exec(detailInsertQuery, valueArgs...)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to insert qualifier details: %w", err)
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

func UpdateQualifierDivisi(param map[string]interface{}) error {

	db, err := db.Default()
	if err != nil {
		return fmt.Errorf("connection to database failed")
	}
	defer db.Close()

	// Safe type assertions
	kostlInput, ok := param["kostl"].(string)
	if !ok || kostlInput == "" {
		return fmt.Errorf("invalid 'kostl' parameter")
	}

	tahunInput, ok := param["tahun"].(string)
	if !ok || tahunInput == "" {
		return fmt.Errorf("invalid 'tahun' parameter")
	}

	entryUser, ok := param["entry_user"].(string)
	if !ok || entryUser == "" {
		return fmt.Errorf("invalid 'entry_user' parameter")
	}

	entryName, ok := param["entry_name"].(string)
	if !ok || entryName == "" {
		return fmt.Errorf("invalid 'entry_name' parameter")
	}

	dataQualifierRaw, ok := param["data_qualifier"].([]interface{})
	if !ok || len(dataQualifierRaw) == 0 {
		return fmt.Errorf("invalid or empty 'data_qualifier'")
	}

	resQualifier, errCode, err, errDetail := GetQualifierDivisiById(param)
	if errDetail != nil {
		return fmt.Errorf("failed to get divisi by id: %w", errDetail)
	}

	if errCode != "000" {
		return fmt.Errorf("failed to get divisi by id: %w", errCode)
	}

	if (resQualifier.Kostl != kostlInput) || (resQualifier.Tahun != tahunInput) {
		var countExistKostl int
		_ = db.QueryRow(`SELECT count(*) FROM mst_qualifier_divisi WHERE kostl = ? and tahun = ?`, param["kostl"].(string), param["tahun"].(string)).Scan(&countExistKostl)
		if countExistKostl > 0 {
			return fmt.Errorf("divisi and year already exist")
		}
	}

	errDeleteExisting := DeleteQualifierDivisi(param)
	if errDeleteExisting != nil {
		return fmt.Errorf("failed to delete existing data: %w", errDeleteExisting)
	}

	errInsert := InsertQualifierDivisi(param)
	if errInsert != nil {
		return fmt.Errorf("failed to insert new data: %w", errInsert)
	}

	return nil

}

func DeleteQualifierDivisi(param map[string]interface{}) error {
	var (
		tahun string
		kostl string
	)

	db, err := db.Default()
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	defer db.Close()

	// Fetch tahun and kostl based on id_mst_divisi
	querySelect := "SELECT tahun, kostl FROM mst_setting_qualifier_divisi WHERE id_mst_divisi = ?"
	err = db.QueryRow(querySelect, param["id_mst_qualifier_divisi"]).Scan(&tahun, &kostl)
	if err != nil {
		return fmt.Errorf("failed to fetch kostl and tahun for deletion: %w", err)
	}
	if kostl == "" || tahun == "" {
		return fmt.Errorf("kostl or tahun not found for the given id_mst_divisi")
	}

	// Begin transaction
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}

	// Prepare delete statements
	stmtDetail, err := tx.Prepare("DELETE FROM mst_setting_qualifier_divisi_detail WHERE kostl = ? and tahun = ?")
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to prepare detail delete statement: %w", err)
	}
	defer stmtDetail.Close()

	stmtMaster, err := tx.Prepare("DELETE FROM mst_setting_qualifier_divisi WHERE kostl = ? and tahun = ?")
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to prepare master delete statement: %w", err)
	}
	defer stmtMaster.Close()

	// Execute deletes
	if _, err = stmtDetail.Exec(kostl, tahun); err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to delete from detail table: %w", err)
	}

	if _, err = stmtMaster.Exec(kostl, tahun); err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to delete from master table: %w", err)
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

func GetQualifierDivisiById(param map[string]interface{}) (st.KpiQualifierDivisi, string, error, error) {
	var result st.KpiQualifierDivisi

	db, err := db.Default()
	if err != nil {
		return result, "ED-004", fmt.Errorf("connection to database failed"), err
	}
	defer db.Close()

	// Main query
	selectedColumn := "id_mst_divisi, kostl, kostl_tx,tahun, entry_user, entry_name, entry_time"
	queryMain := fmt.Sprintf("SELECT %s FROM mst_setting_qualifier_divisi WHERE id_mst_divisi = ?", selectedColumn)

	err = db.QueryRow(queryMain, param["id_mst_qualifier_divisi"].(string)).Scan(
		&result.IdMstDivisi,
		&result.Kostl,
		&result.KostlTx,
		&result.Tahun,
		&result.EntryUser,
		&result.EntryName,
		&result.EntryTime,
	)
	if err != nil {
		return result, "ER-099", fmt.Errorf("data tidak ditemukan"), err
	}

	// Detail query
	queryDetail := `
		SELECT a.id_kpi, a.kpi_qualifier, a.deskripsi, a.bobot_pengurang, a.parameter, a.tahun 
		FROM mst_kpi_qualifier_overall a 
		INNER JOIN mst_setting_qualifier_divisi_detail b ON b.id_qualifier = a.id_kpi 
		WHERE b.kostl = ? AND a.tahun = ?`

	rows, err := db.Query(queryDetail, result.Kostl, result.Tahun)
	if err != nil {
		return result, "ED-007", fmt.Errorf("failed to execute detail query"), err
	}
	defer rows.Close()

	var details st.KpiQualifierOveralls
	for rows.Next() {
		var d st.KpiQualifierOverall
		if err := rows.Scan(
			&d.IdKpiQualifier,
			&d.Kpi_qualifier,
			&d.Deskripsi,
			&d.Bobot_pengurang,
			&d.Parameter,
			&d.Tahun,
		); err != nil {
			return result, "ED-008", fmt.Errorf("failed to scan detail data"), err
		}
		details = append(details, d)
	}

	result.DataQualifier = details
	return result, "000", nil, nil
}
