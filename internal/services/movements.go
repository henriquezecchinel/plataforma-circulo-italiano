package services

import (
	"context"
	"database/sql"
	"strconv"
	"strings"
	"time"

	"circuloitaliano/internal/models"
)

type MovementInput struct {
	Type       string       `json:"type"`
	ItemID     int64        `json:"item_id"`
	Quantity   models.Milli `json:"quantity"`
	Date       string       `json:"date"`
	Donor      string       `json:"donor"`
	Notes      string       `json:"notes"`
	Purpose    string       `json:"purpose"`
	CampaignID *int64       `json:"campaign_id"`
}

const movementSelect = `SELECT m.id,m.type,m.item_id,i.name,i.category,m.quantity_milli,i.unit,m.date,m.donor,m.notes,m.purpose,m.campaign_id,coalesce(c.title,''),m.responsible_name,m.created_at FROM movements m JOIN items i ON i.id=m.item_id LEFT JOIN campaigns c ON c.id=m.campaign_id`

func scanMovement(row scanner) (models.Movement, error) {
	var m models.Movement
	var qty int64
	var campaign sql.NullInt64
	err := row.Scan(&m.ID, &m.Type, &m.ItemID, &m.ItemName, &m.Category, &qty, &m.Unit, &m.Date, &m.Donor, &m.Notes, &m.Purpose, &campaign, &m.CampaignTitle, &m.ResponsibleName, &m.CreatedAt)
	m.Quantity = float64(qty) / 1000
	if campaign.Valid {
		m.CampaignID = &campaign.Int64
	}
	return m, err
}
func (s *Service) CreateMovement(ctx context.Context, input MovementInput, user models.User) (models.Movement, error) {
	var empty models.Movement
	input.Donor = strings.TrimSpace(input.Donor)
	input.Notes = strings.TrimSpace(input.Notes)
	input.Purpose = strings.TrimSpace(input.Purpose)
	if (input.Type != "entry" && input.Type != "exit") || input.ItemID <= 0 || input.Quantity <= 0 || input.Quantity > 1000000000000 || !validDate(input.Date) || !text(input.Donor, 200, false) || !text(input.Notes, 2000, false) || !text(input.Purpose, 500, false) {
		return empty, Invalid("Informe tipo, item, quantidade positiva (até 3 casas decimais), data e textos válidos.")
	}
	if input.Type == "exit" && input.Purpose == "" && input.CampaignID == nil {
		return empty, Invalid("A destinação exige finalidade ou campanha válida.")
	}
	if input.Type == "exit" && input.Donor != "" {
		return empty, Invalid("Doador só pode ser informado em entradas.")
	}
	if input.Type == "entry" && (input.CampaignID != nil || input.Purpose != "") {
		return empty, Invalid("Campanha e finalidade são campos de saída.")
	}
	tx, err := s.Store.DB.BeginTx(ctx, nil)
	if err != nil {
		return empty, err
	}
	defer func() { _ = tx.Rollback() }() // ErrTxDone is expected after a successful commit.
	var exists int64
	if err = tx.QueryRowContext(ctx, "SELECT id FROM items WHERE id=?", input.ItemID).Scan(&exists); err != nil {
		return empty, noRows(err)
	}
	if input.CampaignID != nil {
		var state string
		if err = tx.QueryRowContext(ctx, "SELECT status FROM campaigns WHERE id=?", *input.CampaignID).Scan(&state); err != nil {
			return empty, Invalid("Campanha não encontrada.")
		}
		if state != "published" {
			return empty, Invalid("A destinação deve usar campanha publicada.")
		}
	}
	var result sql.Result
	if input.Type == "entry" {
		result, err = tx.ExecContext(ctx, "UPDATE items SET balance_milli=balance_milli+? WHERE id=? AND balance_milli<=9000000000000000-?", int64(input.Quantity), input.ItemID, int64(input.Quantity))
	} else {
		result, err = tx.ExecContext(ctx, "UPDATE items SET balance_milli=balance_milli-? WHERE id=? AND balance_milli>=?", int64(input.Quantity), input.ItemID, int64(input.Quantity))
	}
	if err != nil {
		return empty, err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return empty, err
	}
	if n != 1 {
		if input.Type == "exit" {
			return empty, conflict("Saldo insuficiente para esta destinação.")
		}
		return empty, conflict("Saldo excede o limite permitido.")
	}
	result, err = tx.ExecContext(ctx, `INSERT INTO movements(type,item_id,quantity_milli,date,donor,notes,purpose,campaign_id,responsible_id,responsible_name,created_at) VALUES(?,?,?,?,?,?,?,?,?,?,?)`, input.Type, input.ItemID, int64(input.Quantity), input.Date, input.Donor, input.Notes, input.Purpose, input.CampaignID, user.ID, user.Name, s.Now().UTC().Format(time.RFC3339Nano))
	if err != nil {
		return empty, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return empty, err
	}
	m, err := scanMovement(tx.QueryRowContext(ctx, movementSelect+" WHERE m.id=?", id))
	if err != nil {
		return empty, err
	}
	if err = tx.Commit(); err != nil {
		return empty, err
	}
	return m, nil
}

type MovementFilter struct {
	From, To, Category, ItemID, Type string
	Page, PageSize                   int
}
type MovementPage struct {
	Items    []models.Movement `json:"items"`
	Total    int               `json:"total"`
	Page     int               `json:"page"`
	PageSize int               `json:"page_size"`
}

func (s *Service) Movements(ctx context.Context, f MovementFilter) (MovementPage, error) {
	page := MovementPage{Items: []models.Movement{}, Page: f.Page, PageSize: f.PageSize}
	if f.Page < 1 || f.Page > 1000000 || f.PageSize < 1 || f.PageSize > 100 || (f.From != "" && !validDate(f.From)) || (f.To != "" && !validDate(f.To)) || (f.From != "" && f.To != "" && f.From > f.To) || !text(f.Category, 100, false) || (f.Type != "" && f.Type != "entry" && f.Type != "exit") {
		return page, Invalid("Filtros ou paginação inválidos (page_size: 1 a 100).")
	}
	if f.ItemID != "" {
		id, err := strconv.ParseInt(f.ItemID, 10, 64)
		if err != nil || id <= 0 {
			return page, Invalid("Filtro de item inválido.")
		}
	}
	where := ` WHERE (?='' OR m.date>=?) AND (?='' OR m.date<=?) AND (?='' OR i.category=?) AND (?='' OR m.item_id=?) AND (?='' OR m.type=?)`
	args := []any{f.From, f.From, f.To, f.To, f.Category, f.Category, f.ItemID, f.ItemID, f.Type, f.Type}
	// Count and page share a snapshot; balance is deliberately not derived here.
	tx, err := s.Store.DB.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return page, err
	}
	defer func() { _ = tx.Rollback() }() // ErrTxDone is expected after a successful commit.
	if err = tx.QueryRowContext(ctx, "SELECT count(*) FROM movements m JOIN items i ON i.id=m.item_id"+where, args...).Scan(&page.Total); err != nil {
		return page, err
	}
	args = append(args, f.PageSize, (f.Page-1)*f.PageSize)
	rows, err := tx.QueryContext(ctx, movementSelect+where+" ORDER BY m.date DESC,m.id DESC LIMIT ? OFFSET ?", args...)
	if err != nil {
		return page, err
	}
	for rows.Next() {
		m, err := scanMovement(rows)
		if err != nil {
			_ = rows.Close()
			return page, err
		}
		page.Items = append(page.Items, m)
	}
	err = rows.Err()
	_ = rows.Close()
	if err != nil {
		return page, err
	}
	return page, tx.Commit()
}
func (s *Service) Dashboard(ctx context.Context) (models.Dashboard, error) {
	d := models.Dashboard{RecentMovements: []models.Movement{}}
	// All dashboard metrics and recent rows come from one consistent snapshot.
	tx, err := s.Store.DB.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return d, err
	}
	defer func() { _ = tx.Rollback() }() // ErrTxDone is expected after a successful commit.
	if err = tx.QueryRowContext(ctx, `SELECT (SELECT count(*) FROM volunteers WHERE status='active'),(SELECT count(*) FROM campaigns WHERE status='published'),(SELECT count(*) FROM items WHERE balance_milli>0),(SELECT count(*) FROM movements)`).Scan(&d.ActiveVolunteers, &d.PublishedCampaigns, &d.ItemsInStock, &d.MovementsCount); err != nil {
		return d, err
	}
	rows, err := tx.QueryContext(ctx, movementSelect+" ORDER BY m.id DESC LIMIT 5")
	if err != nil {
		return d, err
	}
	for rows.Next() {
		m, e := scanMovement(rows)
		if e != nil {
			_ = rows.Close()
			return d, e
		}
		d.RecentMovements = append(d.RecentMovements, m)
	}
	err = rows.Err()
	_ = rows.Close()
	if err != nil {
		return d, err
	}
	return d, tx.Commit()
}
