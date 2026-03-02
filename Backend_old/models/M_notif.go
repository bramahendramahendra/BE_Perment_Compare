package models

import (
	"fmt"
	// "strings"
	// "time"
	// sha256 "crypto/sha256"
	// hex "encoding/hex"
	str "strconv"
    db "api/briperment/config"
    st "api/briperment/struct"
	_ "assets/mysql"
)

func GetNotifAll(param map[string]interface{}) (st.Notifs, int, string, error, error) {
	var Datas = st.Notifs{}
	db, err := db.Default()
	if err != nil {
		return Datas, 0, "ED-004", fmt.Errorf("Connection Database Failed"), err
	}
	defer db.Close()

	var count int

	selected_column := "id_notif, key_notif, desc_notif, user_pengirim, user_penerima, entry_date, jenis_notif, status"

	sql_count := "SELECT count(1) FROM log_notif"
	sql_query := "SELECT "+selected_column+" FROM log_notif"

	// sql_count = sql_count + param["Where"].(string)
	// sql_query = sql_query + param["Where"].(string)

	if param["Where"].(string) != "" {
		sql_query = sql_query + " where "+ param["Where"].(string)
		sql_count = sql_count + " where "+ param["Where"].(string)
	}
	
	if param["Order"].(string) != "" {
		sql_query = sql_query +" order by "+ param["Order"].(string)
	} else {
		sql_query = sql_query +" order by id_notif"
	}

	if (param["Limit"].(string) != "" && param["Page"].(string) != "") && (param["Limit"].(string) !="0" && param["Page"].(string) !="0") {
		int_page, _ := str.Atoi(param["Page"].(string))
		int_limit, _ := str.Atoi(param["Limit"].(string))
		start_page := int_limit*(int_page-1)
		sql_query = sql_query+" limit "+str.Itoa(start_page)+","+param["Limit"].(string)
	} else if param["Limit"].(string) != "" && param["Limit"].(string) !="0" {
		sql_query = sql_query+" limit 0,"+param["Limit"].(string)
	}
	//query count data
	db.QueryRow(sql_count).Scan(&count)
	rows, err := db.Query(sql_query)

	if err != nil {
		return Datas, 0, "ER-099", fmt.Errorf("General Error"), err
	}
	
	defer rows.Close()
	for rows.Next() {
		var each st.Notif
		var err = rows.Scan(&each.IdNotif, &each.KeyNotif, &each.DescNotif, &each.UserPengirim, &each.UserPenerima, &each.EntryDate, &each.JenisNotif, &each.Status)
		
		if err != nil {
			return Datas, 0, "", err, err
		}

		Datas = append(Datas, each)
	}
	
	return Datas, count, "", err, err
}

func GetNotifById(param map[string]interface{}) (st.Notif, error) {
	var each = st.Notif{}
	db, err := db.Default()
	if err != nil {
		return each, err
	}
	defer db.Close()

	var count int
	db.QueryRow("select count(1) from log_notif where id_notif=?", param["IdNotif"].(string)).Scan(&count)

	if count != 0 {
		tx, err := db.Begin()
		if err != nil {
			return each, err
		}
		defer tx.Rollback()

		qry_update := "update log_notif set status = 1 where id_notif = ?"
		res, err := tx.Exec(qry_update, param["IdNotif"].(string))
		if err != nil {
			return each, err
		}

		row, err := res.RowsAffected()
		if err != nil {
			return each, err
		}

		if row == 0 {
			return each, nil
		} else {
			tx.Commit()
			rows := db.QueryRow("select id_notif,key_notif,desc_notif,user_pengirim,user_penerima,entry_date,jenis_notif,status from log_notif where id_notif=?", param["IdNotif"].(string))
			rows.Scan(&each.IdNotif, &each.KeyNotif, &each.DescNotif, &each.UserPengirim, &each.UserPenerima, &each.EntryDate, &each.JenisNotif, &each.Status)		
			return each, err
		}
	} else {
		return each, nil

	}
}

func InsertNotif(key_notif string, desc_notif string, user_pengirim string, user_penerima string, jenis_notif string) (CODE string, DESC string) {
	db, err := db.Default()
	if err != nil {
		CODE = "004"
		DESC = err.Error()
		
		return CODE, DESC
	}
	defer db.Close()

	insert, err := db.Prepare("insert into log_notif (key_notif, desc_notif, user_pengirim, user_penerima, jenis_notif, entry_date) values (?,?,?,?,?,NOW())")

	if err != nil {
		CODE = "004"
		DESC = err.Error()

		return CODE, DESC
	} else {
		_, err := insert.Exec(key_notif,desc_notif,user_pengirim, user_penerima, jenis_notif)

		if err != nil {
			CODE = "004"
			DESC = err.Error()
	
			return CODE, DESC
		}

		CODE = "000"
		DESC = "Create notification success"

		return CODE, DESC
	}
}

func UpdateNotif(param map[string]interface{}) (CODE string, DESC string) {
	db, err := db.Default()
	if err != nil {
		CODE = "004"
		DESC = err.Error()
		
		return CODE, DESC
	}
	defer db.Close()

	insert, err := db.Prepare("update log_notif set status = 1 where status=0 and key_notif = ? and user_penerima=?")

	if err != nil {
		CODE = "004"
		DESC = err.Error()

		return CODE, DESC
	} else {
		_, err := insert.Exec(param["IdPengajuan"].(string), param["User"].(string))

		if err != nil {
			CODE = "004"
			DESC = err.Error()
	
			return CODE, DESC
		}

		CODE = "000"
		DESC = "Create notification success"

		return CODE, DESC
	}
}