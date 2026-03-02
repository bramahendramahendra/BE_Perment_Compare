package models

import (
	"fmt"
	// sha256 "crypto/sha256"
	// hex "encoding/hex"
	str "strconv"
    db "api/briperment/config"
    st "api/briperment/struct"
	_ "assets/mysql"
)

func GetMenu() (st.Menus, error) {
	var Datas = st.Menus{}
	db, err := db.Default()
	if err != nil {
		return nil, err
	}
	defer db.Close()

	sql_query := "select menu_id,menu_parent,menu_icon,menu_title,IFNULL(menu_link, '') as menu_link,level_user from menu where menu_active='1' order by menu_id ASC"
	
	//query data all
	rows, err := db.Query(sql_query)

	for rows.Next() {
		var each st.Menu
		var err = rows.Scan(&each.Menu_id, &each.Menu_parent, &each.Menu_icon, &each.Menu_title, &each.Menu_link, &each.Level_user)
		
        if err != nil {
			return nil, err
        }

        Datas = append(Datas, each)
    }
	return Datas, err
}

func GetUserAll(param map[string]interface{}) (st.Users, int, string, error, error) {
	var Datas = st.Users{}
	db, err := db.Default()
	if err != nil {
		return Datas, 0, "ED-004", fmt.Errorf("Connection Database Failed"), err
	}
	defer db.Close()

	var count int

	// selected_column := "PERNR, SNAME, IFNULL(JGPG, '') JGPG, IFNULL(ESELON, '') ESELON, WERKS , WERKS_TX , BTRTL , BTRTL_TX , KOSTL , KOSTL_TX , ORGEH , ORGEH_TX , STELL , STELL_TX , PLANS , PLANS_TX , HILFM, HTEXT, BRANCH , MAINBR , IS_PEMIMPIN , ADMIN_LEVEL , ORGEH_PGS , ORGEH_PGS_TX , PLANS_PGS , PLANS_PGS_TX , BRANCH_PGS , HILFM_PGS , HTEXT_PGS , TIPE_UKER , REKENING , NPWP, REGION , RGDESC , BRDESC , MBDESC"

	selected_column := "PERNR, SNAME, IFNULL(JGPG, '') JGPG, IFNULL(ESELON, '') ESELON, WERKS, WERKS_TX, BTRTL, BTRTL_TX, KOSTL, KOSTL_TX, ORGEH, ORGEH_TX, IFNULL(STELL, '') STELL, IFNULL(STELL_TX, '') STELL_TX, IFNULL(PLANS, '') PLANS, IFNULL(PLANS_TX, '') PLANS_TX, IFNULL(HILFM, '') HILFM, HTEXT, BRANCH, MAINBR, IS_PEMIMPIN, IFNULL(ADMIN_LEVEL, '') ADMIN_LEVEL , IFNULL(ORGEH_PGS, '') ORGEH_PGS, IFNULL(ORGEH_PGS_TX, '') ORGEH_PGS_TX, IFNULL(PLANS_PGS, '') PLANS_PGS, IFNULL(PLANS_PGS_TX, '') PLANS_PGS_TX, IFNULL(BRANCH_PGS, '') BRANCH_PGS, IFNULL(HILFM_PGS, '') HILFM_PGS, IFNULL(HTEXT_PGS, '') HTEXT_PGS, TIPE_UKER, REKENING, IFNULL(NPWP, '') NPWP, REGION, RGDESC, BRDESC, MBDESC"

	sql_count := "SELECT count(1) FROM user"
	sql_query := "SELECT "+selected_column+" FROM user"

	// sql_count = sql_count + param["Where"].(string)
	// sql_query = sql_query + param["Where"].(string)

	if param["Where"].(string) != "" {
		sql_query = sql_query + " where "+ param["Where"].(string)
		sql_count = sql_count + " where "+ param["Where"].(string)
	}
	
	if param["Order"].(string) != "" {
		sql_query = sql_query +" order by "+ param["Order"].(string)
	} else {
		sql_query = sql_query +" order by SNAME ASC"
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
		var each st.User
		var err = rows.Scan(&each.PERNR, &each.SNAME, &each.JGPG, &each.ESELON, &each.WERKS , &each.WERKS_TX , &each.BTRTL , &each.BTRTL_TX , &each.KOSTL , &each.KOSTL_TX , &each.ORGEH , &each.ORGEH_TX , &each.STELL , &each.STELL_TX , &each.PLANS , &each.PLANS_TX , &each.HILFM, &each.HTEXT, &each.BRANCH , &each.MAINBR , &each.IS_PEMIMPIN , &each.ADMIN_LEVEL , &each.ORGEH_PGS , &each.ORGEH_PGS_TX , &each.PLANS_PGS , &each.PLANS_PGS_TX , &each.BRANCH_PGS , &each.HILFM_PGS , &each.HTEXT_PGS , &each.TIPE_UKER , &each.REKENING , &each.NPWP, &each.REGION , &each.RGDESC , &each.BRDESC , &each.MBDESC)
		
		if err != nil {
			return Datas, 0, "", err, err
		}

		Datas = append(Datas, each)
	}
	
	return Datas, count, "", err, err
}

func GetUserById(param map[string]interface{}) (st.User, string, error, error) {
	var LevelUser	string	
	var countOrgeh	int
	var countHilfm	int

	var each = st.User{}
	db, err := db.Default()
	if err != nil {
		return each, "ED-004", fmt.Errorf("Connection Database Failed"), err
	}
	defer db.Close()

	LevelUser = "pekerja"

	selected_column := "PERNR, SNAME, IFNULL(JGPG, '') JGPG, IFNULL(ESELON, '') ESELON, WERKS, WERKS_TX, BTRTL, BTRTL_TX, KOSTL, KOSTL_TX, ORGEH, ORGEH_TX, IFNULL(STELL, '') STELL, IFNULL(STELL_TX, '') STELL_TX, IFNULL(PLANS, '') PLANS, IFNULL(PLANS_TX, '') PLANS_TX, IFNULL(HILFM, '') HILFM, HTEXT, BRANCH, MAINBR, IS_PEMIMPIN, IFNULL(ADMIN_LEVEL, '') ADMIN_LEVEL , IFNULL(ORGEH_PGS, '') ORGEH_PGS, IFNULL(ORGEH_PGS_TX, '') ORGEH_PGS_TX, IFNULL(PLANS_PGS, '') PLANS_PGS, IFNULL(PLANS_PGS_TX, '') PLANS_PGS_TX, IFNULL(BRANCH_PGS, '') BRANCH_PGS, IFNULL(HILFM_PGS, '') HILFM_PGS, IFNULL(HTEXT_PGS, '') HTEXT_PGS, TIPE_UKER, REKENING, IFNULL(NPWP, '') NPWP, REGION, RGDESC, BRDESC, MBDESC"

	sql_query := "SELECT "+selected_column+" FROM user Where PERNR=?"

	//query count data
	err = db.QueryRow(sql_query, param["USER"].(string)).Scan(&each.PERNR, &each.SNAME, &each.JGPG, &each.ESELON, &each.WERKS , &each.WERKS_TX , &each.BTRTL , &each.BTRTL_TX , &each.KOSTL , &each.KOSTL_TX , &each.ORGEH , &each.ORGEH_TX , &each.STELL , &each.STELL_TX , &each.PLANS , &each.PLANS_TX , &each.HILFM, &each.HTEXT, &each.BRANCH , &each.MAINBR , &each.IS_PEMIMPIN , &each.ADMIN_LEVEL , &each.ORGEH_PGS , &each.ORGEH_PGS_TX , &each.PLANS_PGS , &each.PLANS_PGS_TX , &each.BRANCH_PGS , &each.HILFM_PGS , &each.HTEXT_PGS , &each.TIPE_UKER , &each.REKENING , &each.NPWP, &each.REGION , &each.RGDESC , &each.BRDESC , &each.MBDESC)
	
	if err != nil {
		return each, "ER-099", fmt.Errorf("General Error"), err
	}
	
	err = db.QueryRow("select count(*) from mst_orgeh where ORGEH=?", each.ORGEH).Scan(&countOrgeh)

	if err != nil {
		return each, "ER-099", fmt.Errorf("General Error"), err
	}

	err = db.QueryRow("select count(*) from mst_hilfm where HILFM=?", each.HILFM).Scan(&countHilfm)

	if err != nil {
		return each, "ER-099", fmt.Errorf("General Error"), err
	}

	if countOrgeh > 0 {
		LevelUser = "cds"
	} else if countHilfm > 0 {
		LevelUser = "direksi"
	} else if each.TIPE_UKER == "KP" {
		LevelUser = "pekerja_kp"
	} else if each.TIPE_UKER != "KP" {
		LevelUser = "pekerja_uko"
	}

	each.ADMIN_LEVEL = LevelUser
	
	return each, "", err, err
}

func GetPerspektifAll(param map[string]interface{}) (st.DataPerspektifs, int, string, error, error) {
	var Datas = st.DataPerspektifs{}
	db, err := db.Default()
	if err != nil {
		return Datas, 0, "ED-004", fmt.Errorf("Connection Database Failed"), err
	}
	defer db.Close()

	var count int

	selected_column := "id_perspektif, perspektif"

	sql_count := "SELECT count(1) FROM mst_perspektif"
	sql_query := "SELECT "+selected_column+" FROM mst_perspektif"

	// sql_count = sql_count + param["Where"].(string)
	// sql_query = sql_query + param["Where"].(string)

	if param["Where"].(string) != "" {
		sql_query = sql_query + " where "+ param["Where"].(string)
		sql_count = sql_count + " where "+ param["Where"].(string)
	}
	
	if param["Order"].(string) != "" {
		sql_query = sql_query +" order by "+ param["Order"].(string)
	} else {
		sql_query = sql_query +" order by id_perspektif ASC"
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
		var each st.DataPerspektif
		var err = rows.Scan(&each.IdPerspektif, &each.Perspektif)
		
		if err != nil {
			return Datas, 0, "", err, err
		}

		Datas = append(Datas, each)
	}
	
	return Datas, count, "", err, err
}

func GetDivisiAll(param map[string]interface{}) (st.DataDivisis, int, string, error, error) {
	var Datas = st.DataDivisis{}
	db, err := db.Default()
	if err != nil {
		return Datas, 0, "ED-004", fmt.Errorf("Connection Database Failed"), err
	}
	defer db.Close()

	var count int

	sql_count := "SELECT count(distinct KOSTL, KOSTL_TX) FROM `user` where (WERKS = 'KP00' OR (WERKS = 'PL00' AND BTRTL = 'PL01') OR (WERKS = 'KI00' AND BTRTL = 'KI01')) and HILFM != '098' and KOSTL not in ('PS98000','PS98200') and LEFT(PERNR, 1) != '9'"

	sql_query := "select distinct KOSTL, KOSTL_TX from `user` where (WERKS = 'KP00' OR (WERKS = 'PL00' AND BTRTL = 'PL01') OR (WERKS = 'KI00' AND BTRTL = 'KI01')) and HILFM != '098' and KOSTL not in ('PS98000','PS98200') and LEFT(PERNR, 1) != '9'"

	if param["Where"].(string) != "" {
		sql_query = sql_query + " and "+ param["Where"].(string)
		sql_count = sql_count + " and "+ param["Where"].(string)
	}
	
	if param["Order"].(string) != "" {
		sql_query = sql_query +" order by "+ param["Order"].(string)
	} else {
		sql_query = sql_query +" order by HILFM ASC"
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
		var each st.DataDivisi
		var err = rows.Scan(&each.KOSTL, &each.KOSTL_TX)
		
		if err != nil {
			return Datas, 0, "", err, err
		}

		Datas = append(Datas, each)
	}
	
	return Datas, count, "", err, err
}

func GetItemKpiAll(param map[string]interface{}) (st.DataItemKpis, int, string, error, error) {
	var Datas = st.DataItemKpis{}
	db, err := db.Default()
	if err != nil {
		return Datas, 0, "ED-004", fmt.Errorf("Connection Database Failed"), err
	}
	defer db.Close()

	var count int

	sql_count := "SELECT count(1) FROM mst_kpi"
	sql_query := "select id_kpi, kpi, rumus from mst_kpi"

	if param["Where"].(string) != "" {
		sql_query = sql_query + " where "+ param["Where"].(string)
		sql_count = sql_count + " where "+ param["Where"].(string)
	}
	
	if param["Order"].(string) != "" {
		sql_query = sql_query +" order by "+ param["Order"].(string)
	} else {
		sql_query = sql_query +" order by id_kpi ASC"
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
		var each st.DataItemKpi
		var err = rows.Scan(&each.Id_kpi, &each.Kpi, &each.Rumus)
		
		if err != nil {
			return Datas, 0, "ED-004", err, err
		}

		Datas = append(Datas, each)
	}
	
	return Datas, count, "", err, err
}

func GetStatus(param map[string]interface{}) (st.DataStatuss, int, string, error, error) {
	var Datas = st.DataStatuss{}
	db, err := db.Default()
	if err != nil {
		return Datas, 0, "ED-004", fmt.Errorf("Connection Database Failed"), err
	}
	defer db.Close()

	var count int

	sql_count := "SELECT count(1) FROM mst_status"
	sql_query := "select id_status, status_desc from mst_status"

	//query count data
	db.QueryRow(sql_count).Scan(&count)
	rows, err := db.Query(sql_query)

	if err != nil {
		return Datas, 0, "ER-099", fmt.Errorf("General Error"), err
	}
	
	defer rows.Close()
	for rows.Next() {
		var each st.DataStatus
		var err = rows.Scan(&each.IdStatus, &each.StatusDesc)
		
		if err != nil {
			return Datas, 0, "ED-004", err, err
		}

		Datas = append(Datas, each)
	}
	
	return Datas, count, "", err, err
}

func SetPeriodeRealisasi(param map[string]interface{}) error {

	db, err := db.Default()
	if err != nil {
		return err
	}
	defer db.Close()

	qry 	:= "update mst_realisasi set tgl_awal=?, tgl_akhir=?, user_updated=?, date_updated=NOW()"

	tx, err := db.Begin()
	if err != nil { 
		return err 
	}

	update_periode, err := tx.Prepare(qry)
	if err != nil {
		return err
	} else {
		defer update_periode.Close()

		_, err = update_periode.Exec(param["TanggalAwal"].(string), param["TanggalAkhir"].(string), param["User"].(string))
		
		if err != nil {
			tx.Rollback()
		} else {
			tx.Commit()
		}
	}

	return err
}

func GetPeriodeRealisasi(param map[string]interface{}) (st.PeriodeRealisasi, string, error, error) {

	var each = st.PeriodeRealisasi{}
	db, err := db.Default()
	if err != nil {
		return each, "ED-004", fmt.Errorf("Connection Database Failed"), err
	}
	defer db.Close()

	selected_column := "tgl_awal, tgl_akhir, user_updated, date_updated"

	sql_query := "SELECT "+selected_column+" FROM mst_realisasi"

	//query count data
	err = db.QueryRow(sql_query).Scan(&each.Tgl_awal, &each.Tgl_akhir, &each.User_updated, &each.Date_updated)
	
	if err != nil {
		return each, "ER-099", fmt.Errorf("General Error"), err
	}
	fmt.Println(each)
	return each, "", err, err
}

func GetMstKeteranganProject(param map[string]interface{}) (st.DataKeteranganProjects, int, string, error, error) {
	var Datas = st.DataKeteranganProjects{}
	db, err := db.Default()
	if err != nil {
		return Datas, 0, "ED-004", fmt.Errorf("Connection Database Failed"), err
	}
	defer db.Close()

	var count int

	sql_count := "SELECT count(1) FROM mst_keterangan_project"
	sql_query := "select id, keterangan_project from mst_keterangan_project"

	//query count data
	db.QueryRow(sql_count).Scan(&count)
	rows, err := db.Query(sql_query)

	if err != nil {
		return Datas, 0, "ER-099", fmt.Errorf("General Error"), err
	}
	
	defer rows.Close()
	for rows.Next() {
		var each st.DataKeteranganProject
		var err = rows.Scan(&each.IdKeterangan, &each.Deskripsi)
		
		if err != nil {
			return Datas, 0, "ED-004", err, err
		}

		Datas = append(Datas, each)
	}
	
	return Datas, count, "", err, err
}

func GetIndikatorPencapaian(param map[string]interface{}) (st.IndikatorPencapaians, int, string, error, error) {
	var Datas = st.IndikatorPencapaians{}
	db, err := db.Default()
	if err != nil {
		return Datas, 0, "ED-004", fmt.Errorf("Connection Database Failed"), err
	}
	defer db.Close()

	var count int

	sql_count := "SELECT count(1) FROM indikator_pencapaian"
	sql_query := "SELECT indikator_warna, indikator_value FROM indikator_pencapaian"

	//query count data
	db.QueryRow(sql_count).Scan(&count)
	rows, err := db.Query(sql_query)

	if err != nil {
		return Datas, 0, "ER-099", fmt.Errorf("General Error"), err
	}
	
	defer rows.Close()
	for rows.Next() {
		var each st.IndikatorPencapaian
		var err = rows.Scan(&each.IndikatorWarna, &each.IndikatorValue)
		
		if err != nil {
			return Datas, 0, "ED-004", err, err
		}

		Datas = append(Datas, each)
	}
	
	return Datas, count, "", err, err
}

func InsertKpiQualifier(param map[string]interface{}) error {

	db, err := db.Default()
	if err != nil {
		return err
	}
	defer db.Close()

	qry := "INSERT INTO mst_kpi_qualifier_overall (kpi_qualifier, parameter, deskripsi, bobot_pengurang, tahun) VALUES (?, ?, ?, ?, ?)"

	tx, err := db.Begin()
	if err != nil {
		return err
	}

	insert_kpi_qualifier, err := tx.Prepare(qry)
	if err != nil {
		return err
	} else {
		defer insert_kpi_qualifier.Close()

		_, err = insert_kpi_qualifier.Exec(param["kpi_qualifier"].(string), param["parameter"].(string), param["deskripsi"].(string), param["bobot_pengurang"].(string), param["tahun"].(string))

		if err != nil {
			tx.Rollback()
		} else {
			tx.Commit()
		}
	}

	return err
}

func UpdateKpiQualifier(param map[string]interface{}) error {

	db, err := db.Default()
	if err != nil {
		return err
	}
	defer db.Close()

	qry := "UPDATE mst_kpi_qualifier_overall SET kpi_qualifier = ?, parameter = ?, deskripsi = ?, bobot_pengurang = ?, tahun = ? WHERE id_kpi = ?"

	tx, err := db.Begin()
	if err != nil {
		return err
	}

	update_kpi_qualifier, err := tx.Prepare(qry)
	if err != nil {
		return err
	} else {
		defer update_kpi_qualifier.Close()

		_, err = update_kpi_qualifier.Exec(param["kpi_qualifier"].(string), param["parameter"].(string), param["deskripsi"].(string), param["bobot_pengurang"].(string), param["tahun"].(string), param["id_kpi"].(string))

		if err != nil {
			tx.Rollback()
		} else {
			tx.Commit()
		}
	}

	return err
}

func DeleteKpiQualifier(param map[string]interface{}) error {

	db, err := db.Default()
	if err != nil {
		return err
	}
	defer db.Close()

	qry := "DELETE FROM mst_kpi_qualifier_overall WHERE id_kpi = ?"

	tx, err := db.Begin()
	if err != nil {
		return err
	}

	delete_kpi_qualifier, err := tx.Prepare(qry)
	if err != nil {
		return err
	} else {
		defer delete_kpi_qualifier.Close()

		_, err = delete_kpi_qualifier.Exec(param["id_kpi"].(string))

		if err != nil {
			tx.Rollback()
		} else {
			tx.Commit()
		}
	}

	return err
}

func GetKpiQualifierAll(param map[string]interface{}) (st.KpiQualifierOveralls, int, string, error, error) {

	var Datas = st.KpiQualifierOveralls{}
	db, err := db.Default()
	if err != nil {
		return Datas, 0, "ED-004", fmt.Errorf("Connection Database Failed"), err
	}
	defer db.Close()

	var count int

	//Query count data
	sql_count := "SELECT COUNT(1) FROM mst_kpi_qualifier_overall"
	selected_column := "id_kpi, kpi_qualifier, parameter, deskripsi, bobot_pengurang, tahun"
	sql_query := "SELECT " + selected_column + " FROM mst_kpi_qualifier_overall"

	if param["Where"].(string) != "" {
		sql_query = sql_query + " where " + param["Where"].(string)
		sql_count = sql_count + " where " + param["Where"].(string)
	}

	if param["Order"].(string) != "" {
		sql_query = sql_query + " order by " + param["Order"].(string)
	} else {
		sql_query = sql_query + " order by id_kpi"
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
		var each st.KpiQualifierOverall
		var err = rows.Scan(&each.IdKpiQualifier, &each.Kpi_qualifier, &each.Parameter, &each.Deskripsi, &each.Bobot_pengurang, &each.Tahun)

		if err != nil {
			return Datas, 0, "ED-004", err, err
		}

		Datas = append(Datas, each)
	}

	return Datas, count, "", err, err
}