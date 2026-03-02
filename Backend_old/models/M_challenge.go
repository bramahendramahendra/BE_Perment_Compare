package models

import (
	db "api/briperment/config"
	helper "api/briperment/helper"
	st "api/briperment/struct"
	_ "assets/mysql"
	"fmt"
	str "strconv"
)

func InsertChallenge(param map[string]interface{}) error {
	db, err := db.Default()
	if err != nil {
		return fmt.Errorf("Gagal koneksi database: %w", err)
	}
	defer db.Close()

	if !helper.Contains([]string{"TW1", "TW2", "TW3", "TW4"}, param["triwulan"].(string)) {
		return fmt.Errorf("Triwulan tidak valid!")
	}

	err = helper.ValidateYear(param["tahun"].(string)) // <- Tahun, bukan Year
	if err != nil {
		return fmt.Errorf("Tahun tidak valid: %w", err)
	}

	var count int
	err = db.QueryRow(
		"SELECT count(*) FROM mst_challenge WHERE tahun = ? AND triwulan = ? and nama_challenge = ?",
		param["tahun"].(string),
		param["triwulan"].(string),
		param["nama_challenge"].(string),
	).Scan(&count)
	if err != nil {
		return fmt.Errorf("Gagal cek existing challenge: %w", err)
	}

	if count > 0 {
		return fmt.Errorf("Tahun dan triwulan sudah ada pada data challenge!")
	}

	qry := `
		INSERT INTO mst_challenge 
		(nama_challenge, desc_challenge, tahun, triwulan, entry_user, entry_name, entry_time)
		VALUES (?, ?, ?, ?, ?, ?, NOW())
	`

	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("Gagal mulai transaksi: %w", err)
	}

	stmt, err := tx.Prepare(qry)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("Gagal prepare statement insert: %w", err)
	}
	defer stmt.Close()

	_, err = stmt.Exec(
		param["nama_challenge"].(string),
		param["desc_challenge"].(string),
		param["tahun"].(string),
		param["triwulan"].(string),
		param["entry_user"].(string),
		param["entry_name"].(string),
	)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("Gagal insert challenge: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("Gagal commit transaksi: %w", err)
	}

	return nil
}

func UpdateChallenge(param map[string]interface{}) error {
	var (
		count int
		each  st.Challenge
	)

	if !helper.Contains([]string{"TW1", "TW2", "TW3", "TW4"}, param["triwulan"].(string)) {
		return fmt.Errorf("Triwulan tidak valid!")
	}

	err := helper.ValidateYear(param["tahun"].(string)) //
	if err != nil {
		return fmt.Errorf("Tahun tidak valid: %w", err)
	}

	db, err := db.Default()
	if err != nil {
		return fmt.Errorf("ED-004: Connection Database Failed: %w", err)
	}
	defer db.Close()

	sqlQuery := `
		SELECT id_challenge, nama_challenge, desc_challenge, tahun, triwulan, entry_user, entry_name, entry_time
		FROM mst_challenge
		WHERE id_challenge = ?
		LIMIT 1
	`
	err = db.QueryRow(sqlQuery, param["id_challenge"].(string)).Scan(
		&each.IdChallenge,
		&each.NamaChallenge,
		&each.DescChallenge,
		&each.Tahun,
		&each.Triwulan,
		&each.EntryUser,
		&each.EntryName,
		&each.EntryTime,
	)
	if err != nil {
		return fmt.Errorf("ER-099: Data tidak ditemukan: %w", err)
	}

	// Kalau nama challenge berubah, cek apakah tahun + triwulan sudah ada
	if param["nama_challenge"].(string) != each.NamaChallenge {
		err = db.QueryRow(
			"SELECT count(*) FROM mst_challenge WHERE tahun = ? AND triwulan = ? AND nama_challenge = ?",
			param["tahun"].(string),
			param["triwulan"].(string),
			param["nama_challenge"].(string),
		).Scan(&count)
		if err != nil {
			return fmt.Errorf("Gagal cek tahun dan triwulan: %w", err)
		}

		if count > 0 {
			return fmt.Errorf("Tahun ,triwulan dan nama challenge sudah ada pada data challenge!")
		}
	}

	// Update data
	err = actUpdateChallenge(param)
	if err != nil {
		return fmt.Errorf("Gagal update challenge: %w", err)
	}

	return nil
}

func actUpdateChallenge(param map[string]interface{}) error {
	db, err := db.Default()
	if err != nil {
		return fmt.Errorf("Connection Database Failed: %w", err)
	}
	defer db.Close()

	qry := `
		UPDATE mst_challenge 
		SET nama_challenge = ?, desc_challenge = ?, tahun =?, triwulan = ?, entry_user = ?, entry_name = ?, entry_time = NOW()
		WHERE id_challenge = ?
	`

	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("Gagal mulai transaksi: %w", err)
	}

	stmt, err := tx.Prepare(qry)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("Gagal prepare statement: %w", err)
	}
	defer stmt.Close()

	_, err = stmt.Exec(
		param["nama_challenge"].(string),
		param["desc_challenge"].(string),
		param["tahun"].(string),
		param["triwulan"].(string),
		param["entry_user"].(string),
		param["entry_name"].(string),
		param["id_challenge"].(string),
	)

	if err != nil {
		tx.Rollback()
		return fmt.Errorf("Gagal execute update: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("Gagal commit transaksi: %w", err)
	}

	return nil
}

func DeleteChallenge(param map[string]interface{}) error {

	db, err := db.Default()
	if err != nil {
		return err
	}
	defer db.Close()

	qry := "DELETE FROM mst_challenge WHERE id_challenge = ?"

	tx, err := db.Begin()
	if err != nil {
		return err
	}

	delete_method, err := tx.Prepare(qry)
	if err != nil {
		return err
	} else {
		defer delete_method.Close()

		_, err = delete_method.Exec(param["id_challenge"].(string))

		if err != nil {
			tx.Rollback()
		} else {
			tx.Commit()
		}
	}

	return err
}

func GetChallengeAll(param map[string]interface{}) (st.Challenges, int, string, error, error) {

	var Datas = st.Challenges{}
	db, err := db.Default()
	if err != nil {
		return Datas, 0, "ED-004", fmt.Errorf("Connection Database Failed"), err
	}
	defer db.Close()

	var count int

	//Query count data
	sql_count := "SELECT COUNT(1) FROM mst_challenge"
	selected_column := "id_challenge, nama_challenge, desc_challenge,tahun,triwulan, entry_user, entry_name, entry_time"
	sql_query := "SELECT " + selected_column + " FROM mst_challenge"

	if param["Where"].(string) != "" {
		sql_query = sql_query + " where " + param["Where"].(string)
		sql_count = sql_count + " where " + param["Where"].(string)
	}

	if param["Order"].(string) != "" {
		sql_query = sql_query + " order by " + param["Order"].(string)
	} else {
		sql_query = sql_query + " order by id_challenge"
	}

	if (param["Limit"].(string) != "" && param["Page"].(string) != "") && (param["Limit"].(string) != "0" && param["Page"].(string) != "0") {
		int_page, _ := str.Atoi(param["Page"].(string))
		int_limit, _ := str.Atoi(param["Limit"].(string))
		start_page := int_limit * (int_page - 1)
		sql_query = sql_query + " limit " + str.Itoa(start_page) + "," + param["Limit"].(string)
	} else if param["Limit"].(string) != "" && param["Limit"].(string) != "0" {
		sql_query = sql_query + " limit 0," + param["Limit"].(string)
	}

	db.QueryRow(sql_count).Scan(&count)
	//query data
	rows, err := db.Query(sql_query)
	if err != nil {
		return Datas, 0, "ER-099", fmt.Errorf("General Error"), err
	}

	defer rows.Close()
	for rows.Next() {
		var each st.Challenge
		var err = rows.Scan(&each.IdChallenge, &each.NamaChallenge, &each.DescChallenge, &each.Tahun, &each.Triwulan, &each.EntryUser, &each.EntryName, &each.EntryTime)

		if err != nil {
			return Datas, 0, "ED-004", err, err
		}

		Datas = append(Datas, each)
	}

	return Datas, count, "", err, err
}

func GetChallengeById(param map[string]interface{}) (st.Challenge, string, error, error) {

	var each = st.Challenge{}
	db, err := db.Default()
	if err != nil {
		return each, "ED-004", fmt.Errorf("Connection Database Failed"), err
	}
	defer db.Close()

	selected_column := "id_challenge, nama_challenge, desc_challenge,tahun,triwulan, entry_user, entry_name, entry_time"

	sql_query := "SELECT " + selected_column + " FROM mst_challenge Where id_challenge = ?"

	err = db.QueryRow(sql_query, param["id_challenge"].(string)).Scan(&each.IdChallenge, &each.NamaChallenge, &each.DescChallenge, &each.Tahun, &each.Triwulan, &each.EntryUser, &each.EntryName, &each.EntryTime)

	if err != nil {
		return each, "ER-099", fmt.Errorf("Data tidak ditemukan"), err
	}

	return each, "", err, err
}
