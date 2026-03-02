package models

import (
	"fmt"
	"strings"

	// "time"
	// sha256 "crypto/sha256"
	// hex "encoding/hex"
	db "api/briperment/config"
	st "api/briperment/struct"
	_ "assets/mysql"
	str "strconv"
)

func InsertKPI(param map[string]interface{}) error {
	db, err := db.Default()
	if err != nil {
		return err
	}
	defer db.Close()

	var countExist int
	db.QueryRow("SELECT count(id_pengajuan) FROM data_kpi WHERE tahun=? AND triwulan=? AND kostl=?", param["Tahun"].(string), param["Triwulan"].(string), param["Kostl"].(string)).Scan(&countExist)

	if countExist == 0 {
		var orgeh string
		var orgeh_tx string
		db.QueryRow("select orgeh, orgeh_tx from user where kostl=? order by HILFM asc", param["Kostl"].(string)).Scan(&orgeh, &orgeh_tx)

		var qry string
		if param["SaveAsDraft"].(string) == "1" {
			qry = "INSERT INTO data_kpi (id_pengajuan, tahun, triwulan, kostl, kostl_tx, orgeh, orgeh_tx, entry_user, entry_name, entry_time, approval_posisi, approval_list, status) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 70)"
		} else {
			qry = "INSERT INTO data_kpi (id_pengajuan, tahun, triwulan, kostl, kostl_tx, orgeh, orgeh_tx, entry_user, entry_name, entry_time, approval_posisi, approval_list) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)"
		}
		qry_kpi := "INSERT INTO data_kpi_detail (id_pengajuan, id_detail, tahun, triwulan, id_kpi, kpi, rumus, id_perspektif, id_keterangan_project) VALUES %s"
		qry_kpi_detail := "INSERT INTO data_kpi_subdetail (id_pengajuan, id_detail, id_sub_detail, tahun, triwulan, id_kpi, kpi, rumus, otomatis, bobot, capping, target_triwulan, target_kuantitatif_triwulan, target_tahunan, target_kuantitatif_tahunan, deskripsi_glossary, item_qualifier, deskripsi_qualifier, target_qualifier, id_keterangan_project, id_qualifier) VALUES %s"
		// qry_kpi_detail	:= "INSERT INTO data_kpi_subdetail (id_pengajuan, id_detail, id_sub_detail, tahun, triwulan, id_kpi, kpi, rumus, otomatis, bobot, capping, target_triwulan, target_kuantitatif_triwulan, target_tahunan, target_kuantitatif_tahunan) VALUES %s"
		qry_challenge := "INSERT INTO data_challenge_detail (id_pengajuan, id_detail_challenge, tahun, triwulan, nama_challenge, deskripsi_challenge) VALUES %s"
		qry_method := "INSERT INTO data_method_detail (id_pengajuan, id_detail_method, tahun, triwulan, nama_method, deskripsi_method) VALUES %s"

		valueChallengeStrings := []string{}
		valueChallengeArgs := []interface{}{}

		valueMethodStrings := []string{}
		valueMethodArgs := []interface{}{}

		DataChallengeAll := param["ChallengeList"].([]interface{})
		DataMethodAll := param["MethodList"].([]interface{})

		challengeLimit := len(DataChallengeAll)
		methodLimit := len(DataMethodAll)

		for i := 0; i < int(challengeLimit); i++ {
			DataDetail := DataChallengeAll[i].(map[string]interface{})

			valueChallengeStrings = append(valueChallengeStrings, "(?, ?, ?, ?, ?, ?)")
			valueChallengeArgs = append(valueChallengeArgs, DataDetail["idPengajuan"].(string))
			valueChallengeArgs = append(valueChallengeArgs, DataDetail["idDetailChallenge"].(string))
			valueChallengeArgs = append(valueChallengeArgs, DataDetail["tahun"].(string))
			valueChallengeArgs = append(valueChallengeArgs, DataDetail["triwulan"].(string))
			valueChallengeArgs = append(valueChallengeArgs, DataDetail["namaChallenge"].(string))
			valueChallengeArgs = append(valueChallengeArgs, DataDetail["deskripsiChallenge"].(string))
		}

		for i := 0; i < int(methodLimit); i++ {
			DataDetail := DataMethodAll[i].(map[string]interface{})

			valueMethodStrings = append(valueMethodStrings, "(?, ?, ?, ?, ?, ?)")
			valueMethodArgs = append(valueMethodArgs, DataDetail["idPengajuan"].(string))
			valueMethodArgs = append(valueMethodArgs, DataDetail["idDetailMethod"].(string))
			valueMethodArgs = append(valueMethodArgs, DataDetail["tahun"].(string))
			valueMethodArgs = append(valueMethodArgs, DataDetail["triwulan"].(string))
			valueMethodArgs = append(valueMethodArgs, DataDetail["namaMethod"].(string))
			valueMethodArgs = append(valueMethodArgs, DataDetail["deskripsiMethod"].(string))
		}

		valueStrings := []string{}
		valueArgs := []interface{}{}

		valueSubStrings := []string{}
		valueSubArgs := []interface{}{}

		DataKPIAll := param["Kpi"].([]interface{})

		limit := len(DataKPIAll)

		for i := 0; i < int(limit); i++ {
			DataDetail := DataKPIAll[i].(map[string]interface{})

			valueStrings = append(valueStrings, "(?, ?, ?, ?, ?, ?, ?, ?, ?)")
			valueArgs = append(valueArgs, DataDetail["idPengajuan"].(string))
			valueArgs = append(valueArgs, DataDetail["id"].(string))
			valueArgs = append(valueArgs, DataDetail["tahun"].(string))
			valueArgs = append(valueArgs, DataDetail["triwulan"].(string))
			valueArgs = append(valueArgs, DataDetail["idKpi"].(string))
			valueArgs = append(valueArgs, DataDetail["kpi"].(string))
			valueArgs = append(valueArgs, DataDetail["rumus"].(string))
			valueArgs = append(valueArgs, DataDetail["persfektif"].(string))
			valueArgs = append(valueArgs, DataDetail["keterangan_project"].(string))

			DataSubKPIAll := DataDetail["subKPI"].([]interface{})

			subLimit := len(DataSubKPIAll)

			for j := 0; j < int(subLimit); j++ {
				DataSubDetail := DataSubKPIAll[j].(map[string]interface{})
				valueSubStrings = append(valueSubStrings, "(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)")
				valueSubArgs = append(valueSubArgs, DataSubDetail["idPengajuan"])
				valueSubArgs = append(valueSubArgs, DataSubDetail["idDetail"])
				valueSubArgs = append(valueSubArgs, DataSubDetail["idSubDetail"])
				valueSubArgs = append(valueSubArgs, DataSubDetail["tahun"])
				valueSubArgs = append(valueSubArgs, DataSubDetail["triwulan"])
				valueSubArgs = append(valueSubArgs, DataSubDetail["subKPIId"])
				valueSubArgs = append(valueSubArgs, DataSubDetail["subKPIVal"])
				valueSubArgs = append(valueSubArgs, DataSubDetail["rumus"])
				valueSubArgs = append(valueSubArgs, DataSubDetail["otomatis"])
				valueSubArgs = append(valueSubArgs, DataSubDetail["bobot"])
				valueSubArgs = append(valueSubArgs, DataSubDetail["capping"])
				valueSubArgs = append(valueSubArgs, DataSubDetail["targetTriwulan"])
				valueSubArgs = append(valueSubArgs, DataSubDetail["targetKuantitatifTriwulan"])
				valueSubArgs = append(valueSubArgs, DataSubDetail["targetTahunan"])
				valueSubArgs = append(valueSubArgs, DataSubDetail["targetKuantitatifTahunan"])
				valueSubArgs = append(valueSubArgs, DataSubDetail["deskripsiGlossary"])
				valueSubArgs = append(valueSubArgs, DataSubDetail["qualifierItem"])
				valueSubArgs = append(valueSubArgs, DataSubDetail["qualifierDeskripsi"])
				valueSubArgs = append(valueSubArgs, DataSubDetail["qualifierTarget"])
				valueSubArgs = append(valueSubArgs, DataSubDetail["keteranganProject"])
				valueSubArgs = append(valueSubArgs, DataSubDetail["qualifier"])
			}
		}
		qry_kpi = fmt.Sprintf(qry_kpi, strings.Join(valueStrings, ","))

		qry_kpi_detail = fmt.Sprintf(qry_kpi_detail, strings.Join(valueSubStrings, ","))

		qry_challenge = fmt.Sprintf(qry_challenge, strings.Join(valueChallengeStrings, ","))
		qry_method = fmt.Sprintf(qry_method, strings.Join(valueMethodStrings, ","))

		tx, err := db.Begin()
		if err != nil {
			return err
		}

		insert_kpi, err := tx.Prepare(qry)
		if err == nil {
			defer insert_kpi.Close()
			_, err = insert_kpi.Exec(param["IDPengajuan"].(string), param["Tahun"].(string), param["Triwulan"].(string), param["Kostl"].(string), param["KostlTx"].(string), orgeh, orgeh_tx, param["EntryUser"].(string), param["EntryName"].(string), param["EntryTime"].(string), param["ApprovalPosisi"].(string), param["ApprovalList"].(string))

			if err == nil {
				insert_detail, err := tx.Prepare(qry_kpi)
				if err == nil {
					defer insert_detail.Close()
					_, err = insert_detail.Exec(valueArgs...)

					if err == nil {
						insert_challenge_detail, err := tx.Prepare(qry_challenge)

						if err == nil {
							defer insert_challenge_detail.Close()
							_, err = insert_challenge_detail.Exec(valueChallengeArgs...)

							if err == nil {
								insert_method_detail, err := tx.Prepare(qry_method)

								if err == nil {
									defer insert_method_detail.Close()
									_, err = insert_method_detail.Exec(valueMethodArgs...)

									if err == nil {
										insert_subDetail, err := tx.Prepare(qry_kpi_detail)

										if err == nil {
											defer insert_subDetail.Close()
											_, err = insert_subDetail.Exec(valueSubArgs...)

											if err == nil {
												code, desc := InsertNotif(param["IDPengajuan"].(string), param["KostlTx"].(string), param["User"].(string), param["ApprovalPosisi"].(string), "approval_penyusunan")
												if code == "000" {
													tx.Commit()
													return nil
												} else {
													tx.Rollback()
													return fmt.Errorf(desc)
												}
											} else {
												tx.Rollback()
												return err
											}
										} else {
											tx.Rollback()
											return err
										}
									} else {
										tx.Rollback()
										return err
									}
								} else {
									tx.Rollback()
									return err
								}
							} else {
								tx.Rollback()
								return err
							}
						} else {
							tx.Rollback()
							return err
						}
					} else {
						tx.Rollback()
						return err
					}
				} else {
					tx.Rollback()
					return err
				}
			} else {
				tx.Rollback()
				return err
			}
		} else {
			tx.Rollback()
			return err
		}
	} else {
		return fmt.Errorf("Gagal menyimpan pengajuan! Pengajuan sudah tersedia!")
	}
}
func GetKPIAll(param map[string]interface{}) (st.Kpis, int, string, error, error) {
	var Datas = st.Kpis{}
	db, err := db.Default()
	if err != nil {
		return Datas, 0, "ED-004", fmt.Errorf("Connection Database Failed"), err
	}
	defer db.Close()

	var count int

	selected_column := "a.id_pengajuan, a.tahun, a.triwulan, a.kostl, a.kostl_tx, a.orgeh, a.orgeh_tx, a.entry_user, a.entry_name, a.entry_time, a.approval_posisi, a.approval_list, a.status,a.entry_user_realisasi,a.entry_name_realisasi,IFNULL(a.entry_time_realisasi,'') entry_time_realisasi,IFNULL(a.approval_list_realisasi,'') approval_list_realisasi, ifnull(a.catatan_tolakan,'') catatan_tolakan, b.status_desc as status_desc,a.total_bobot, a.total_pencapaian, IFNULL(a.entry_user_validasi,'') entry_user_validasi,IFNULL(a.entry_name_validasi,'') entry_name_validasi, IFNULL(a.entry_time_validasi,'') entry_time_validasi, IFNULL(a.approval_list_validasi,'') approval_list_validasi,IFNULL(a.lampiran_validasi,'') lampiran_validasi, a.total_bobot_pengurang, a.total_pencapaian_post, IFNULL(a.qualifier_overall_validasi,'') qualifier_overall_validasi "

	sql_query := "SELECT " + selected_column + " FROM data_kpi a INNER JOIN mst_status b ON a.status=b.id_status"
	sql_detail := "SELECT a.id_pengajuan, a.id_detail, a.tahun, a.triwulan, a.id_kpi, a.kpi, a.rumus, a.id_perspektif, b.perspektif, a.id_keterangan_project, IFNULL(c.keterangan_project, '') keterangan_project, IFNULL(a.lampiran_file, '') lampiran_file FROM data_kpi_detail a INNER JOIN mst_perspektif b ON a.id_perspektif=b.id_perspektif LEFT JOIN mst_keterangan_project c ON a.id_keterangan_project=c.id WHERE a.id_pengajuan=?"
	//sql_sub_detail := "SELECT a.id_pengajuan, a.id_detail, a.id_sub_detail, a.tahun, a.triwulan, a.id_kpi, a.kpi, a.rumus, a.otomatis, a.bobot, a.capping, a.target_triwulan, a.target_kuantitatif_triwulan, a.target_tahunan, a.target_kuantitatif_tahunan, IFNULL(a.realisasi, '') realisasi, IFNULL(a.realisasi_kuantitatif, '') realisasi_kuantitatif, IFNULL(a.realisasi_keterangan, '') realisasi_keterangan, IFNULL(a.realisasi_validated, '') realisasi_validated, IFNULL(a.realisasi_kuantitatif_validated, '') realisasi_kuantitatif_validated, IFNULL(a.validasi_keterangan, '') validasi_keterangan, IFNULL(a.pencapaian, '') pencapaian, IFNULL(a.skor, '') skor, IFNULL(a.deskripsi_glossary, '') deskripsi_glossary, IFNULL(a.item_qualifier, '') item_qualifier, IFNULL(a.deskripsi_qualifier, '') deskripsi_qualifier, IFNULL(a.target_qualifier, '') target_qualifier, IFNULL(a.id_keterangan_project, '') id_keterangan_project, IFNULL(a.id_qualifier, '') id_qualifier, IFNULL(a.realisasi_qualifier, '') realisasi_qualifier, IFNULL(a.realisasi_kuantitatif_qualifier, '') realisasi_kuantitatif_qualifier, IFNULL(a.pencapaian_qualifier_validated, '') pencapaian_qualifier_validated, IFNULL(a.pencapaian_post_qualifier_validated, '') pencapaian_post_qualifier_validated  FROM data_kpi_subdetail a WHERE a.id_detail=?"
	sql_sub_detail := "SELECT a.id_pengajuan, a.id_detail, a.id_sub_detail, a.tahun, a.triwulan, a.id_kpi, a.kpi, a.rumus, a.otomatis, a.bobot, a.capping, a.target_triwulan, a.target_kuantitatif_triwulan, a.target_tahunan, a.target_kuantitatif_tahunan, IFNULL(a.realisasi, '') realisasi, IFNULL(a.realisasi_kuantitatif, '') realisasi_kuantitatif, IFNULL(a.realisasi_keterangan, '') realisasi_keterangan, IFNULL(a.realisasi_validated, '') realisasi_validated, IFNULL(a.realisasi_kuantitatif_validated, '') realisasi_kuantitatif_validated, IFNULL(a.validasi_keterangan, '') validasi_keterangan, IFNULL(a.pencapaian, '') pencapaian, IFNULL(a.skor, '') skor, IFNULL(a.deskripsi_glossary, '') deskripsi_glossary, IFNULL(a.item_qualifier, '') item_qualifier, IFNULL(a.deskripsi_qualifier, '') deskripsi_qualifier, IFNULL(a.target_qualifier, '') target_qualifier, IFNULL(a.id_keterangan_project, '') id_keterangan_project, IFNULL(a.id_qualifier, '') id_qualifier, IFNULL(a.realisasi_qualifier, '') realisasi_qualifier, IFNULL(a.realisasi_kuantitatif_qualifier, '') realisasi_kuantitatif_qualifier, IFNULL(a.pencapaian_qualifier_validated, '') pencapaian_qualifier_validated, IFNULL(a.pencapaian_post_qualifier_validated, '') pencapaian_post_qualifier_validated, IFNULL(c.keterangan_project, '') keterangan_project FROM data_kpi_subdetail a LEFT JOIN mst_keterangan_project c ON a.id_keterangan_project=c.id WHERE a.id_detail=?"
	sql_count := "SELECT count(1) FROM data_kpi a INNER JOIN mst_status b ON a.status=b.id_status"

	sql_challenge_detail := "SELECT a.id_pengajuan, a.id_detail_challenge, a.tahun, a.triwulan, a.nama_challenge, a.deskripsi_challenge, IFNULL(a.realisasi_challenge, '') realisasi_challenge, IFNULL(a.lampiran_evidence, '') lampiran_evidence FROM data_challenge_detail a WHERE a.id_pengajuan=?"
	sql_method_detail := "SELECT a.id_pengajuan, a.id_detail_method, a.tahun, a.triwulan, a.nama_method, a.deskripsi_method, IFNULL(a.realisasi_method, '') realisasi_method, IFNULL(a.lampiran_evidence, '') lampiran_evidence FROM data_method_detail a WHERE a.id_pengajuan=?"

	if param["Where"].(string) != "" {
		sql_query = sql_query + " where " + param["Where"].(string)
		sql_count = sql_count + " where " + param["Where"].(string)
	}

	if param["Order"].(string) != "" {
		sql_query = sql_query + " order by " + param["Order"].(string)
	} else {
		sql_query = sql_query + " order by a.id_pengajuan"
	}

	if (param["Limit"].(string) != "" && param["Page"].(string) != "") && (param["Limit"].(string) != "0" && param["Page"].(string) != "0") {
		int_page, _ := str.Atoi(param["Page"].(string))
		int_limit, _ := str.Atoi(param["Limit"].(string))
		start_page := int_limit * (int_page - 1)
		sql_query = sql_query + " limit " + str.Itoa(start_page) + "," + param["Limit"].(string)
	} else if param["Limit"].(string) != "" && param["Limit"].(string) != "0" {
		sql_query = sql_query + " limit 0," + param["Limit"].(string)
	}
	//query count data
	db.QueryRow(sql_count).Scan(&count)
	rows, err := db.Query(sql_query)

	if err != nil {
		return Datas, 0, "ER-099", fmt.Errorf("General Error"), err
	}

	defer rows.Close()
	for rows.Next() {
		var each st.Kpi
		var err = rows.Scan(&each.IdPengajuan, &each.Tahun, &each.Triwulan, &each.Kostl, &each.Kostl_tx, &each.Orgeh, &each.Orgeh_tx, &each.Entry_user, &each.Entry_name, &each.Entry_time, &each.Approval_posisi, &each.Approval_list, &each.Status, &each.EntryUserRealisasi, &each.EntryNameRealisasi, &each.EntryTimeRealisasi, &each.ApprovalListRealisasi, &each.CatatanTolakan, &each.StatusDesc, &each.TotalBobot, &each.TotalPencapaian, &each.EntryUserValidasi, &each.EntryNameValidasi, &each.EntryTimeValidasi, &each.ApprovalListValidasi, &each.LampiranValidasi, &each.TotalBobotPengurang, &each.TotalPencapaianPost, &each.QualifierOverallValidasi)

		if err != nil {
			return Datas, 0, "", err, err
		}

		KpiDetails := each.KpiDetail

		rowsDetail, err := db.Query(sql_detail, each.IdPengajuan)

		if err != nil {
			return Datas, 0, "", err, err
		}

		for rowsDetail.Next() {
			var kpiDetail st.KpiDetail
			var err = rowsDetail.Scan(&kpiDetail.IdPengajuan, &kpiDetail.IdDetail, &kpiDetail.Tahun, &kpiDetail.Triwulan, &kpiDetail.IdKpi, &kpiDetail.Kpi, &kpiDetail.Rumus, &kpiDetail.IdPerspektif, &kpiDetail.Perspektif, &kpiDetail.IdKeteranganProject, &kpiDetail.KeteranganProject, &kpiDetail.LampiranFile)
			if err != nil {
				return Datas, 0, "", err, err
			}

			KpiSubDetails := kpiDetail.KpiSubDetail

			rowsSubDetail, err := db.Query(sql_sub_detail, kpiDetail.IdDetail)

			if err != nil {
				return Datas, 0, "", err, err
			}

			for rowsSubDetail.Next() {
				var kpiSubDetail st.KpiSubDetail
				var err = rowsSubDetail.Scan(&kpiSubDetail.IdPengajuan, &kpiSubDetail.IdDetail, &kpiSubDetail.IdSubDetail, &kpiSubDetail.Tahun, &kpiSubDetail.Triwulan, &kpiSubDetail.IdKpi, &kpiSubDetail.Kpi, &kpiSubDetail.Rumus, &kpiSubDetail.Otomatis, &kpiSubDetail.Bobot, &kpiSubDetail.Capping, &kpiSubDetail.TargetTriwulan, &kpiSubDetail.TargetKuantitatifTriwulan, &kpiSubDetail.TargetTahunan, &kpiSubDetail.TargetKuantitatifTahunan, &kpiSubDetail.Realisasi, &kpiSubDetail.RealisasiKuantitatif, &kpiSubDetail.RealisasiKeterangan, &kpiSubDetail.RealisasiValidated, &kpiSubDetail.RealisasiKuantitatifValidated, &kpiSubDetail.ValidasiKeterangan, &kpiSubDetail.Pencapaian, &kpiSubDetail.Skor, &kpiSubDetail.DeskripsiGlossary, &kpiSubDetail.ItemQualifier, &kpiSubDetail.DeskripsiQualifier, &kpiSubDetail.TargetQualifier, &kpiSubDetail.IdKeteranganProject, &kpiSubDetail.IdQualifier, &kpiSubDetail.RealisasiQualifier, &kpiSubDetail.RealisasiKuantitatifQualifier, &kpiSubDetail.PencapaianQualifierValidated, &kpiSubDetail.PencapaianPostQualifierValidated, &kpiSubDetail.KeteranganProject)
				if err != nil {
					return Datas, 0, "", err, err
				}

				KpiSubDetails = append(KpiSubDetails, kpiSubDetail)
			}
			kpiDetail.KpiSubDetail = KpiSubDetails

			KpiDetails = append(KpiDetails, kpiDetail)
		}
		each.KpiDetail = KpiDetails

		ChallengeDetails := each.ChallengeDetail

		rowsChallengeDetail, err := db.Query(sql_challenge_detail, each.IdPengajuan)

		if err != nil {
			return Datas, 0, "", err, err
		}

		for rowsChallengeDetail.Next() {
			var challengeDetail st.ChallengeDetail
			var err = rowsChallengeDetail.Scan(&challengeDetail.IdPengajuan, &challengeDetail.IdDetailChallenge, &challengeDetail.Tahun, &challengeDetail.Triwulan, &challengeDetail.NamaChallenge, &challengeDetail.DeskripsiChallenge, &challengeDetail.RealisasiChallenge, &challengeDetail.LampiranEvidence)
			if err != nil {
				return Datas, 0, "", err, err
			}

			ChallengeDetails = append(ChallengeDetails, challengeDetail)
		}
		each.ChallengeDetail = ChallengeDetails

		MethodDetails := each.MethodDetail

		rowsMethodDetail, err := db.Query(sql_method_detail, each.IdPengajuan)

		if err != nil {
			return Datas, 0, "", err, err
		}

		for rowsMethodDetail.Next() {
			var methodDetail st.MethodDetail
			var err = rowsMethodDetail.Scan(&methodDetail.IdPengajuan, &methodDetail.IdDetailMethod, &methodDetail.Tahun, &methodDetail.Triwulan, &methodDetail.NamaMethod, &methodDetail.DeskripsiMethod, &methodDetail.RealisasiMethod, &methodDetail.LampiranEvidence)
			if err != nil {
				return Datas, 0, "", err, err
			}

			MethodDetails = append(MethodDetails, methodDetail)
		}
		each.MethodDetail = MethodDetails

		Datas = append(Datas, each)
	}

	return Datas, count, "", err, err
}
func PenyusunanBatal(param map[string]interface{}) error {
	var count int

	db, err := db.Default()
	if err != nil {
		return err
	}
	defer db.Close()

	db.QueryRow("select count(1) as count from data_kpi where id_pengajuan=?", param["IdPengajuan"].(string)).Scan(&count)

	if count == 1 {
		qry := "UPDATE data_kpi SET status=71 where id_pengajuan=?"

		tx, err := db.Begin()
		if err != nil {
			return err
		}

		update_kpi, errPrepareUpdateKPI := tx.Prepare(qry)
		if errPrepareUpdateKPI != nil {
			err = errPrepareUpdateKPI
		}

		if err != nil {
			return err
		} else {
			defer update_kpi.Close()

			_, errExecUpdateKPI := update_kpi.Exec(param["IdPengajuan"].(string))
			if errExecUpdateKPI == nil {
				tx.Commit()
			} else {
				tx.Rollback()
			}
		}
	} else {
		fmt.Errorf("Data not found (ID : ", param["IdPengajuan"].(string), " )")
	}

	return err
}
func ApprovalPenyusunan(param map[string]interface{}) error {
	var count int
	db, err := db.Default()
	if err != nil {
		return err
	}
	defer db.Close()

	db.QueryRow("SELECT count(id_pengajuan) FROM data_kpi WHERE status=0 AND approval_posisi=? AND id_pengajuan=?", param["User"].(string), param["IdPengajuan"].(string)).Scan(&count)

	if count > 0 {
		tx, _ := db.Begin()

		if param["Status"].(string) == "approve" {

			if param["ApprovalPosisi"].(string) == "" {
				update_data, err := tx.Prepare("UPDATE data_kpi SET status=2, approval_list=? WHERE id_pengajuan=?")

				if err != nil {
					return err
				} else {
					defer update_data.Close()

					_, err := update_data.Exec(param["ApprovalList"].(string), param["IdPengajuan"].(string))
					if err != nil {
						tx.Rollback()
						return err
					} else {
						tx.Commit()
						return err
					}
				}
			} else {

				update_data, err := tx.Prepare("UPDATE data_kpi SET approval_posisi=?, approval_list=? WHERE id_pengajuan=?")

				if err != nil {
					return err
				} else {
					defer update_data.Close()

					_, err_data := update_data.Exec(param["ApprovalPosisi"].(string), param["ApprovalList"].(string), param["IdPengajuan"].(string))

					if err_data != nil {
						tx.Rollback()
						return err_data
					} else {
						code, desc := InsertNotif(param["IdPengajuan"].(string), "Approval Penyusunan, ID : "+param["IdPengajuan"].(string), param["User"].(string), param["ApprovalPosisi"].(string), "approval_penyusunan")

						if code == "000" {
							tx.Commit()
							return err_data
						} else {
							return fmt.Errorf(desc)
						}
					}
				}
			}

		} else if param["Status"].(string) == "reject" {
			var entryuser string
			db.QueryRow("SELECT entry_user FROM data_kpi WHERE id_pengajuan=?", param["IdPengajuan"].(string)).Scan(&entryuser)

			update_data, err := tx.Prepare("UPDATE data_kpi SET status=1, approval_list=?, catatan_tolakan=? WHERE id_pengajuan=?")

			if err != nil {
				return err
			} else {
				defer update_data.Close()

				_, err_data := update_data.Exec(param["ApprovalList"].(string), param["CatatanTolak"].(string), param["IdPengajuan"].(string))

				if err_data != nil {
					tx.Rollback()
					return err_data
				} else {
					code, desc := InsertNotif(param["IdPengajuan"].(string), "Penyusunan Ditolak, ID : "+param["IdPengajuan"].(string), param["User"].(string), entryuser, "penyusunan_ditolak")

					if code == "000" {
						tx.Commit()
						return err_data
					} else {
						return fmt.Errorf(desc)
					}
				}
			}

		}
	} else {
		return fmt.Errorf("Data Not Found")
	}
	return err
}
func UpdateKPI(param map[string]interface{}) error {
	db, err := db.Default()
	if err != nil {
		return err
	}
	defer db.Close()

	var count int
	db.QueryRow("SELECT count(id_pengajuan) FROM data_kpi WHERE status IN (1, 70, 71) AND entry_user=? AND id_pengajuan=?", param["User"].(string), param["IdPengajuanOld"].(string)).Scan(&count)

	if count > 0 {

		var catatanTolakan string
		db.QueryRow("SELECT catatan_tolakan FROM data_kpi WHERE id_pengajuan=?", param["IdPengajuanOld"].(string)).Scan(&catatanTolakan)

		var orgeh string
		var orgeh_tx string
		db.QueryRow("select orgeh, orgeh_tx from user where kostl=? order by HILFM asc", param["Kostl"].(string)).Scan(&orgeh, &orgeh_tx)

		var qry string
		if param["SaveAsDraft"].(string) == "1" {
			qry = "INSERT INTO data_kpi (id_pengajuan, tahun, triwulan, kostl, kostl_tx, orgeh, orgeh_tx, entry_user, entry_name, entry_time, approval_posisi, approval_list, catatan_tolakan, status) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 70)"
		} else {
			qry = "INSERT INTO data_kpi (id_pengajuan, tahun, triwulan, kostl, kostl_tx, orgeh, orgeh_tx, entry_user, entry_name, entry_time, approval_posisi, approval_list, catatan_tolakan) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)"
		}

		qry_kpi := "INSERT INTO data_kpi_detail (id_pengajuan, id_detail, tahun, triwulan, id_kpi, kpi, rumus, id_perspektif, id_keterangan_project) VALUES %s"
		qry_kpi_detail := "INSERT INTO data_kpi_subdetail (id_pengajuan, id_detail, id_sub_detail, tahun, triwulan, id_kpi, kpi, rumus, otomatis, bobot, capping, target_triwulan, target_kuantitatif_triwulan, target_tahunan, target_kuantitatif_tahunan, deskripsi_glossary, item_qualifier, deskripsi_qualifier, target_qualifier, id_keterangan_project, id_qualifier) VALUES %s"

		qry_challenge := "INSERT INTO data_challenge_detail (id_pengajuan, id_detail_challenge, tahun, triwulan, nama_challenge, deskripsi_challenge) VALUES %s"
		qry_method := "INSERT INTO data_method_detail (id_pengajuan, id_detail_method, tahun, triwulan, nama_method, deskripsi_method) VALUES %s"

		valueChallengeStrings := []string{}
		valueChallengeArgs := []interface{}{}

		valueMethodStrings := []string{}
		valueMethodArgs := []interface{}{}

		DataChallengeAll := param["ChallengeList"].([]interface{})
		DataMethodAll := param["MethodList"].([]interface{})

		challengeLimit := len(DataChallengeAll)
		methodLimit := len(DataMethodAll)

		for i := 0; i < int(challengeLimit); i++ {
			DataDetail := DataChallengeAll[i].(map[string]interface{})

			valueChallengeStrings = append(valueChallengeStrings, "(?, ?, ?, ?, ?, ?)")
			valueChallengeArgs = append(valueChallengeArgs, DataDetail["idPengajuan"].(string))
			valueChallengeArgs = append(valueChallengeArgs, DataDetail["idDetailChallenge"].(string))
			valueChallengeArgs = append(valueChallengeArgs, DataDetail["tahun"].(string))
			valueChallengeArgs = append(valueChallengeArgs, DataDetail["triwulan"].(string))
			valueChallengeArgs = append(valueChallengeArgs, DataDetail["namaChallenge"].(string))
			valueChallengeArgs = append(valueChallengeArgs, DataDetail["deskripsiChallenge"].(string))
		}

		for i := 0; i < int(methodLimit); i++ {
			DataDetail := DataMethodAll[i].(map[string]interface{})

			valueMethodStrings = append(valueMethodStrings, "(?, ?, ?, ?, ?, ?)")
			valueMethodArgs = append(valueMethodArgs, DataDetail["idPengajuan"].(string))
			valueMethodArgs = append(valueMethodArgs, DataDetail["idDetailMethod"].(string))
			valueMethodArgs = append(valueMethodArgs, DataDetail["tahun"].(string))
			valueMethodArgs = append(valueMethodArgs, DataDetail["triwulan"].(string))
			valueMethodArgs = append(valueMethodArgs, DataDetail["namaMethod"].(string))
			valueMethodArgs = append(valueMethodArgs, DataDetail["deskripsiMethod"].(string))
		}

		valueStrings := []string{}
		valueArgs := []interface{}{}

		valueSubStrings := []string{}
		valueSubArgs := []interface{}{}

		DataKPIAll := param["Kpi"].([]interface{})

		limit := len(DataKPIAll)

		for i := 0; i < int(limit); i++ {
			DataDetail := DataKPIAll[i].(map[string]interface{})

			valueStrings = append(valueStrings, "(?, ?, ?, ?, ?, ?, ?, ?, ?)")
			valueArgs = append(valueArgs, DataDetail["idPengajuan"].(string))
			valueArgs = append(valueArgs, DataDetail["id"].(string))
			valueArgs = append(valueArgs, DataDetail["tahun"].(string))
			valueArgs = append(valueArgs, DataDetail["triwulan"].(string))
			valueArgs = append(valueArgs, DataDetail["idKpi"].(string))
			valueArgs = append(valueArgs, DataDetail["kpi"].(string))
			valueArgs = append(valueArgs, DataDetail["rumus"].(string))
			valueArgs = append(valueArgs, DataDetail["persfektif"].(string))
			valueArgs = append(valueArgs, DataDetail["keterangan_project"].(string))

			DataSubKPIAll := DataDetail["subKPI"].([]interface{})

			subLimit := len(DataSubKPIAll)

			for j := 0; j < int(subLimit); j++ {
				DataSubDetail := DataSubKPIAll[j].(map[string]interface{})
				valueSubStrings = append(valueSubStrings, "(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)")
				valueSubArgs = append(valueSubArgs, DataSubDetail["idPengajuan"])
				valueSubArgs = append(valueSubArgs, DataSubDetail["idDetail"])
				valueSubArgs = append(valueSubArgs, DataSubDetail["idSubDetail"])
				valueSubArgs = append(valueSubArgs, DataSubDetail["tahun"])
				valueSubArgs = append(valueSubArgs, DataSubDetail["triwulan"])
				valueSubArgs = append(valueSubArgs, DataSubDetail["subKPIId"])
				valueSubArgs = append(valueSubArgs, DataSubDetail["subKPIVal"])
				valueSubArgs = append(valueSubArgs, DataSubDetail["rumus"])
				valueSubArgs = append(valueSubArgs, DataSubDetail["otomatis"])
				valueSubArgs = append(valueSubArgs, DataSubDetail["bobot"])
				valueSubArgs = append(valueSubArgs, DataSubDetail["capping"])
				valueSubArgs = append(valueSubArgs, DataSubDetail["targetTriwulan"])
				valueSubArgs = append(valueSubArgs, DataSubDetail["targetKuantitatifTriwulan"])
				valueSubArgs = append(valueSubArgs, DataSubDetail["targetTahunan"])
				valueSubArgs = append(valueSubArgs, DataSubDetail["targetKuantitatifTahunan"])
				valueSubArgs = append(valueSubArgs, DataSubDetail["deskripsiGlossary"])
				valueSubArgs = append(valueSubArgs, DataSubDetail["qualifierItem"])
				valueSubArgs = append(valueSubArgs, DataSubDetail["qualifierDeskripsi"])
				valueSubArgs = append(valueSubArgs, DataSubDetail["qualifierTarget"])
				valueSubArgs = append(valueSubArgs, DataSubDetail["keteranganProject"])
				valueSubArgs = append(valueSubArgs, DataSubDetail["qualifier"])
			}
		}
		qry_kpi = fmt.Sprintf(qry_kpi, strings.Join(valueStrings, ","))

		qry_kpi_detail = fmt.Sprintf(qry_kpi_detail, strings.Join(valueSubStrings, ","))

		qry_challenge = fmt.Sprintf(qry_challenge, strings.Join(valueChallengeStrings, ","))
		qry_method = fmt.Sprintf(qry_method, strings.Join(valueMethodStrings, ","))

		tx, err := db.Begin()
		if err != nil {
			return err
		}

		insert_kpi, err := tx.Prepare(qry)
		if err == nil {
			defer insert_kpi.Close()
			_, err = insert_kpi.Exec(param["IDPengajuan"].(string), param["Tahun"].(string), param["Triwulan"].(string), param["Kostl"].(string), param["KostlTx"].(string), orgeh, orgeh_tx, param["EntryUser"].(string), param["EntryName"].(string), param["EntryTime"].(string), param["ApprovalPosisi"].(string), param["ApprovalList"].(string), catatanTolakan)

			if err == nil {
				insert_detail, err := tx.Prepare(qry_kpi)
				if err == nil {
					defer insert_detail.Close()
					_, err = insert_detail.Exec(valueArgs...)

					if err == nil {
						insert_challenge_detail, err := tx.Prepare(qry_challenge)

						if err == nil {
							defer insert_challenge_detail.Close()
							_, err = insert_challenge_detail.Exec(valueChallengeArgs...)

							if err == nil {
								insert_method_detail, err := tx.Prepare(qry_method)

								if err == nil {
									defer insert_method_detail.Close()
									_, err = insert_method_detail.Exec(valueMethodArgs...)

									if err == nil {
										insert_subDetail, err := tx.Prepare(qry_kpi_detail)

										if err == nil {
											defer insert_subDetail.Close()
											_, err = insert_subDetail.Exec(valueSubArgs...)

											if err == nil {
												code, desc := InsertNotif(param["IDPengajuan"].(string), param["KostlTx"].(string), param["User"].(string), param["ApprovalPosisi"].(string), "approval_penyusunan")
												if code == "000" {

													db.QueryRow("delete from data_kpi where id_pengajuan=?", param["IdPengajuanOld"].(string))
													db.QueryRow("delete from data_kpi_detail where id_pengajuan=?", param["IdPengajuanOld"].(string))
													db.QueryRow("delete from data_kpi_subdetail where id_pengajuan=?", param["IdPengajuanOld"].(string))

													db.QueryRow("delete from data_challenge_detail where id_pengajuan=?", param["IdPengajuanOld"].(string))
													db.QueryRow("delete from data_method_detail where id_pengajuan=?", param["IdPengajuanOld"].(string))

													tx.Commit()
													return nil
												} else {
													tx.Rollback()
													return fmt.Errorf(desc)
												}
											} else {
												tx.Rollback()
												return err
											}
										} else {
											tx.Rollback()
											return err
										}
									} else {
										tx.Rollback()
										return err
									}
								} else {
									tx.Rollback()
									return err
								}
							} else {
								tx.Rollback()
								return err
							}
						} else {
							tx.Rollback()
							return err
						}
					} else {
						tx.Rollback()
						return err
					}
				} else {
					tx.Rollback()
					return err
				}
			} else {
				tx.Rollback()
				return err
			}
		} else {
			tx.Rollback()
			return err
		}
	} else {
		return fmt.Errorf("Data tidak ditemukan!")
	}
}
