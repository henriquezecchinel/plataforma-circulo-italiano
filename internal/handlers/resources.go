package handlers

import (
	"net/http"
	"strconv"

	"circuloitaliano/internal/models"
	"circuloitaliano/internal/services"
)

func (a *API) items(w http.ResponseWriter, r *http.Request) error {
	items, err := a.Service.Items(r.Context(), r.URL.Query().Get("category"), r.URL.Query().Get("q"))
	if err != nil {
		return err
	}
	return respond(w, 200, map[string]any{"items": items})
}
func (a *API) createItem(w http.ResponseWriter, r *http.Request) error {
	var input struct {
		Name     string `json:"name"`
		Category string `json:"category"`
		Unit     string `json:"unit"`
	}
	if err := decode(w, r, &input); err != nil {
		return err
	}
	item, err := a.Service.CreateItem(r.Context(), models.Item{Name: input.Name, Category: input.Category, Unit: input.Unit})
	if err != nil {
		return err
	}
	return respond(w, 201, item)
}
func (a *API) movements(w http.ResponseWriter, r *http.Request) error {
	q := r.URL.Query()
	page, size := 1, 20
	var err error
	if q.Has("page") {
		page, err = strconv.Atoi(q.Get("page"))
		if err != nil {
			return services.Invalid("Página inválida.")
		}
	}
	if q.Has("page_size") {
		size, err = strconv.Atoi(q.Get("page_size"))
		if err != nil {
			return services.Invalid("Tamanho de página inválido.")
		}
	}
	list, err := a.Service.Movements(r.Context(), services.MovementFilter{From: q.Get("from"), To: q.Get("to"), Category: q.Get("category"), ItemID: q.Get("item_id"), Type: q.Get("type"), Page: page, PageSize: size})
	if err != nil {
		return err
	}
	return respond(w, 200, list)
}
func (a *API) createMovement(w http.ResponseWriter, r *http.Request) error {
	var input services.MovementInput
	if err := decode(w, r, &input); err != nil {
		return err
	}
	m, err := a.Service.CreateMovement(r.Context(), input, current(r))
	if err != nil {
		return err
	}
	return respond(w, 201, m)
}
func (a *API) volunteers(w http.ResponseWriter, r *http.Request) error {
	items, err := a.Service.Volunteers(r.Context(), r.URL.Query().Get("q"), r.URL.Query().Get("status"))
	if err != nil {
		return err
	}
	return respond(w, 200, map[string]any{"items": items})
}
func (a *API) createVolunteer(w http.ResponseWriter, r *http.Request) error {
	var input struct {
		Name         string `json:"name"`
		Contact      string `json:"contact"`
		Availability string `json:"availability"`
	}
	if err := decode(w, r, &input); err != nil {
		return err
	}
	v, err := a.Service.SaveVolunteer(r.Context(), models.Volunteer{Name: input.Name, Contact: input.Contact, Availability: input.Availability}, true)
	if err != nil {
		return err
	}
	return respond(w, 201, v)
}
func (a *API) updateVolunteer(w http.ResponseWriter, r *http.Request) error {
	n, err := id(r)
	if err != nil {
		return err
	}
	var input struct {
		Name         string `json:"name"`
		Contact      string `json:"contact"`
		Availability string `json:"availability"`
		Status       string `json:"status"`
	}
	if err = decode(w, r, &input); err != nil {
		return err
	}
	v, err := a.Service.SaveVolunteer(r.Context(), models.Volunteer{ID: n, Name: input.Name, Contact: input.Contact, Availability: input.Availability, Status: input.Status}, false)
	if err != nil {
		return err
	}
	return respond(w, 200, v)
}
func (a *API) campaigns(w http.ResponseWriter, r *http.Request) error {
	items, err := a.Service.Campaigns(r.Context())
	if err != nil {
		return err
	}
	return respond(w, 200, map[string]any{"items": items})
}

type campaignInput struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	StartDate   string `json:"start_date"`
	EndDate     string `json:"end_date"`
	Location    string `json:"location"`
	Contact     string `json:"contact"`
	NeededItems string `json:"needed_items"`
}

func (c campaignInput) model() models.Campaign {
	return models.Campaign{Title: c.Title, Description: c.Description, StartDate: c.StartDate, EndDate: c.EndDate, Location: c.Location, Contact: c.Contact, NeededItems: c.NeededItems}
}
func (a *API) createCampaign(w http.ResponseWriter, r *http.Request) error {
	var input campaignInput
	if err := decode(w, r, &input); err != nil {
		return err
	}
	c, err := a.Service.SaveCampaign(r.Context(), input.model(), true)
	if err != nil {
		return err
	}
	return respond(w, 201, c)
}
func (a *API) updateCampaign(w http.ResponseWriter, r *http.Request) error {
	n, err := id(r)
	if err != nil {
		return err
	}
	var input campaignInput
	if err = decode(w, r, &input); err != nil {
		return err
	}
	c := input.model()
	c.ID = n
	c, err = a.Service.SaveCampaign(r.Context(), c, false)
	if err != nil {
		return err
	}
	return respond(w, 200, c)
}
func (a *API) publishCampaign(w http.ResponseWriter, r *http.Request) error {
	return a.transition(w, r, "published")
}
func (a *API) closeCampaign(w http.ResponseWriter, r *http.Request) error {
	return a.transition(w, r, "closed")
}
func (a *API) transition(w http.ResponseWriter, r *http.Request, target string) error {
	n, err := id(r)
	if err != nil {
		return err
	}
	if err = empty(w, r); err != nil {
		return err
	}
	c, err := a.Service.TransitionCampaign(r.Context(), n, target)
	if err != nil {
		return err
	}
	return respond(w, 200, c)
}
