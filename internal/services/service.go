package services

import (
	"context"
	"database/sql"
	"errors"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"circuloitaliano/internal/db"
	"circuloitaliano/internal/models"
)

type Error struct {
	Status  int
	Message string
}

func (e *Error) Error() string      { return e.Message }
func Invalid(message string) error  { return &Error{400, message} }
func missing() error                { return &Error{404, "Registro não encontrado."} }
func conflict(message string) error { return &Error{409, message} }
func noRows(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return missing()
	}
	return err
}

type Service struct {
	Store      *db.Store
	Now        func() time.Time
	SessionTTL time.Duration
}

func New(store *db.Store) *Service {
	return &Service{Store: store, Now: time.Now, SessionTTL: 8 * time.Hour}
}
func text(s string, max int, required bool) bool {
	return utf8.ValidString(s) && !strings.ContainsRune(s, 0) && utf8.RuneCountInString(s) <= max && (!required || strings.TrimSpace(s) != "")
}
func validDate(date string) bool {
	parsed, err := time.Parse("2006-01-02", date)
	return err == nil && parsed.Format("2006-01-02") == date && parsed.Year() >= 2000 && parsed.Year() <= 2100
}
func validContact(s string) bool {
	if !text(s, 200, false) {
		return false
	}
	if strings.Contains(s, "@") {
		_, err := mail.ParseAddress(s)
		return err == nil
	}
	return true
}

func (s *Service) Items(ctx context.Context, category, q string) ([]models.Item, error) {
	if !text(category, 100, false) || !text(q, 150, false) {
		return nil, Invalid("Filtro excede o tamanho permitido.")
	}
	rows, err := s.Store.DB.QueryContext(ctx, "SELECT id,name,category,unit,balance_milli FROM items WHERE (?='' OR category=?) AND (?='' OR instr(lower(name),lower(?))>0) ORDER BY name,id", category, category, q, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []models.Item{}
	for rows.Next() {
		var i models.Item
		var n int64
		if err = rows.Scan(&i.ID, &i.Name, &i.Category, &i.Unit, &n); err != nil {
			return nil, err
		}
		i.Balance = float64(n) / 1000
		items = append(items, i)
	}
	return items, rows.Err()
}
func (s *Service) CreateItem(ctx context.Context, i models.Item) (models.Item, error) {
	i.Name = strings.TrimSpace(i.Name)
	i.Category = strings.TrimSpace(i.Category)
	i.Unit = strings.TrimSpace(i.Unit)
	if !text(i.Name, 150, true) || !text(i.Category, 100, true) || !text(i.Unit, 30, true) {
		return i, Invalid("Informe nome, categoria e unidade válidos (máximo 150/100/30 caracteres).")
	}
	r, err := s.Store.DB.ExecContext(ctx, "INSERT INTO items(name,category,unit) VALUES(?,?,?) ON CONFLICT(name,category,unit) DO NOTHING", i.Name, i.Category, i.Unit)
	if err != nil {
		return i, err
	}
	n, err := r.RowsAffected()
	if err != nil {
		return i, err
	}
	if n == 0 {
		return i, conflict("Já existe item com este nome, categoria e unidade.")
	}
	i.ID, err = r.LastInsertId()
	i.Balance = 0
	return i, err
}

func (s *Service) Volunteers(ctx context.Context, q, status string) ([]models.Volunteer, error) {
	if !text(q, 150, false) || (status != "" && status != "active" && status != "inactive") {
		return nil, Invalid("Filtro de voluntários inválido.")
	}
	rows, err := s.Store.DB.QueryContext(ctx, "SELECT id,name,contact,availability,status FROM volunteers WHERE (?='' OR instr(lower(name||' '||contact||' '||availability),lower(?))>0) AND (?='' OR status=?) ORDER BY name,id", q, q, status, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []models.Volunteer{}
	for rows.Next() {
		var v models.Volunteer
		if err = rows.Scan(&v.ID, &v.Name, &v.Contact, &v.Availability, &v.Status); err != nil {
			return nil, err
		}
		items = append(items, v)
	}
	return items, rows.Err()
}
func (s *Service) SaveVolunteer(ctx context.Context, v models.Volunteer, create bool) (models.Volunteer, error) {
	v.Name = strings.TrimSpace(v.Name)
	v.Contact = strings.TrimSpace(v.Contact)
	v.Availability = strings.TrimSpace(v.Availability)
	if create {
		v.Status = "active"
	}
	if !text(v.Name, 150, true) || !validContact(v.Contact) || !text(v.Availability, 500, false) || (v.Status != "active" && v.Status != "inactive") {
		return v, Invalid("Nome, contato, disponibilidade ou situação do voluntário inválidos.")
	}
	var r sql.Result
	var err error
	if create {
		r, err = s.Store.DB.ExecContext(ctx, "INSERT INTO volunteers(name,contact,availability,status) VALUES(?,?,?,?)", v.Name, v.Contact, v.Availability, v.Status)
	} else {
		r, err = s.Store.DB.ExecContext(ctx, "UPDATE volunteers SET name=?,contact=?,availability=?,status=? WHERE id=?", v.Name, v.Contact, v.Availability, v.Status, v.ID)
	}
	if err != nil {
		return v, err
	}
	if create {
		v.ID, err = r.LastInsertId()
	} else {
		var n int64
		n, err = r.RowsAffected()
		if err == nil && n == 0 {
			return v, missing()
		}
	}
	return v, err
}

const campaignColumns = "id,title,description,start_date,end_date,location,contact,needed_items,status"

type scanner interface{ Scan(...any) error }

func scanCampaign(row scanner) (models.Campaign, error) {
	var c models.Campaign
	err := row.Scan(&c.ID, &c.Title, &c.Description, &c.StartDate, &c.EndDate, &c.Location, &c.Contact, &c.NeededItems, &c.Status)
	return c, err
}
func (s *Service) Campaigns(ctx context.Context) ([]models.Campaign, error) {
	rows, err := s.Store.DB.QueryContext(ctx, "SELECT "+campaignColumns+" FROM campaigns ORDER BY start_date DESC,id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []models.Campaign{}
	for rows.Next() {
		c, err := scanCampaign(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, c)
	}
	return items, rows.Err()
}
func (s *Service) PublicCampaigns(ctx context.Context) ([]models.PublicCampaign, error) {
	rows, err := s.Store.DB.QueryContext(ctx, "SELECT "+campaignColumns+" FROM campaigns WHERE status='published' ORDER BY start_date DESC,id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []models.PublicCampaign{}
	for rows.Next() {
		c, err := scanCampaign(rows)
		if err != nil {
			return nil, err
		}
		//nolint:gosimple // Keep an explicit public-field whitelist if the internal model gains private fields.
		items = append(items, models.PublicCampaign{ID: c.ID, Title: c.Title, Description: c.Description, StartDate: c.StartDate, EndDate: c.EndDate, Location: c.Location, Contact: c.Contact, NeededItems: c.NeededItems, Status: c.Status})
	}
	return items, rows.Err()
}
func (s *Service) SaveCampaign(ctx context.Context, c models.Campaign, create bool) (models.Campaign, error) {
	c.Title = strings.TrimSpace(c.Title)
	c.Description = strings.TrimSpace(c.Description)
	c.Location = strings.TrimSpace(c.Location)
	c.Contact = strings.TrimSpace(c.Contact)
	c.NeededItems = strings.TrimSpace(c.NeededItems)
	if !text(c.Title, 180, true) || !text(c.Description, 5000, true) || !validDate(c.StartDate) || !validDate(c.EndDate) || c.EndDate < c.StartDate || !text(c.Location, 250, false) || !validContact(c.Contact) || (c.Location == "" && c.Contact == "") || !text(c.NeededItems, 2000, true) {
		return c, Invalid("Informe título, descrição, período válido, local ou contato e itens necessários.")
	}
	if create {
		r, err := s.Store.DB.ExecContext(ctx, "INSERT INTO campaigns(title,description,start_date,end_date,location,contact,needed_items) VALUES(?,?,?,?,?,?,?)", c.Title, c.Description, c.StartDate, c.EndDate, c.Location, c.Contact, c.NeededItems)
		if err != nil {
			return c, err
		}
		c.ID, err = r.LastInsertId()
		c.Status = "draft"
		return c, err
	}
	tx, err := s.Store.DB.BeginTx(ctx, nil)
	if err != nil {
		return c, err
	}
	defer func() { _ = tx.Rollback() }() // ErrTxDone is expected after a successful commit.
	var status string
	if err = tx.QueryRowContext(ctx, "SELECT status FROM campaigns WHERE id=?", c.ID).Scan(&status); err != nil {
		return c, noRows(err)
	}
	if status == "closed" {
		return c, conflict("Campanha encerrada não pode ser editada.")
	}
	if _, err = tx.ExecContext(ctx, "UPDATE campaigns SET title=?,description=?,start_date=?,end_date=?,location=?,contact=?,needed_items=? WHERE id=?", c.Title, c.Description, c.StartDate, c.EndDate, c.Location, c.Contact, c.NeededItems, c.ID); err != nil {
		return c, err
	}
	c.Status = status
	return c, tx.Commit()
}
func (s *Service) TransitionCampaign(ctx context.Context, id int64, target string) (models.Campaign, error) {
	tx, err := s.Store.DB.BeginTx(ctx, nil)
	if err != nil {
		return models.Campaign{}, err
	}
	defer func() { _ = tx.Rollback() }() // ErrTxDone is expected after a successful commit.
	c, err := scanCampaign(tx.QueryRowContext(ctx, "SELECT "+campaignColumns+" FROM campaigns WHERE id=?", id))
	if err != nil {
		return c, noRows(err)
	}
	if target == "published" && c.Status != "draft" {
		return c, conflict("Somente rascunhos podem ser publicados.")
	}
	if target == "published" && c.EndDate < s.Now().UTC().Format("2006-01-02") {
		return c, Invalid("Não é possível publicar campanha com período encerrado.")
	}
	if target == "closed" && c.Status != "published" {
		return c, conflict("Somente campanhas publicadas podem ser encerradas.")
	}
	if target != "closed" && target != "published" {
		return c, Invalid("Transição inválida.")
	}
	if _, err = tx.ExecContext(ctx, "UPDATE campaigns SET status=? WHERE id=?", target, id); err != nil {
		return c, err
	}
	c.Status = target
	return c, tx.Commit()
}
