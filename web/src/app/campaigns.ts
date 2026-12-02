import { Component, inject, signal, OnInit, computed } from "@angular/core";
import { CommonModule } from "@angular/common";
import { FormsModule, NgForm } from "@angular/forms";
import { RouterLink } from "@angular/router";
import { Api, Campaign, Notice, Icon, Modal, errorText } from "./core";
@Component({
  selector: "app-campaigns",
  standalone: true,
  imports: [CommonModule, FormsModule, RouterLink, Icon, Modal],
  template: `<div class="page-heading">
      <div>
        <span class="eyebrow">INICIATIVAS QUE CONECTAM</span>
        <h1>Campanhas</h1>
        <p class="muted">
          Prepare, publique e acompanhe cada iniciativa solidária.
        </p>
      </div>
      <button class="button primary" (click)="open()">
        <app-icon name="plus" />Criar campanha
      </button>
    </div>
    <div class="list-toolbar">
      <div
        class="segment status-filter"
        aria-label="Filtrar campanhas por situação"
      >
        @for (s of statuses; track s.value) {
          <button
            type="button"
            [class.active]="filter() === s.value"
            [attr.aria-pressed]="filter() === s.value"
            (click)="filter.set(s.value)"
          >
            {{ s.label }}
          </button>
        }
      </div>
      <a class="text-link" routerLink="/campanhas"
        >Ver página pública<app-icon name="external"
      /></a>
    </div>
    @if (loading()) {
      <p class="loading" role="status">Carregando campanhas…</p>
    } @else if (error()) {
      <div class="error-box" role="alert">
        {{ error()
        }}<button class="button secondary" (click)="load()">
          Tentar novamente
        </button>
      </div>
    } @else if (!visible().length) {
      <section class="panel empty">
        <app-icon name="campaign" />
        <h2>Nenhuma campanha nesta situação</h2>
        <p>Crie um rascunho ou selecione outro filtro para continuar.</p>
      </section>
    } @else {
      <div class="admin-campaign-grid">
        @for (c of visible(); track c.id) {
          <article class="panel admin-campaign">
            <div class="admin-campaign-top">
              <span class="campaign-symbol"><app-icon name="campaign" /></span
              ><span
                class="badge"
                [class.neutral]="c.status === 'draft'"
                [class.closed]="c.status === 'closed'"
                >{{ statusLabel(c.status) }}</span
              >
            </div>
            <h2>{{ c.title }}</h2>
            <p class="campaign-description">{{ c.description }}</p>
            <div class="campaign-detail">
              <app-icon name="calendar" /><span
                >{{ c.start_date | date: "dd/MM/yyyy" : "UTC" }} a
                {{ c.end_date | date: "dd/MM/yyyy" : "UTC" }}</span
              >
            </div>
            @if (c.location) {
              <div class="campaign-detail">
                <app-icon name="pin" /><span>{{ c.location }}</span>
              </div>
            }
            @if (c.contact) {
              <p class="small muted">Contato: {{ c.contact }}</p>
            }
            <div class="needed">
              <strong>Itens necessários</strong>
              <p>{{ c.needed_items }}</p>
            </div>
            <div class="campaign-status-note">
              {{
                c.status === "draft"
                  ? "Rascunho: visível somente na gestão."
                  : c.status === "published"
                    ? "Publicada: disponível na página pública."
                    : "Encerrada: não aparece na página pública."
              }}
            </div>
            <div class="card-actions">
              <button
                class="button secondary compact"
                (click)="open(c)"
                [disabled]="c.status === 'closed'"
                [attr.aria-label]="'Editar campanha ' + c.title"
              >
                <app-icon name="edit" />Editar
              </button>
              @if (c.status === "draft") {
                <button
                  class="button primary compact"
                  (click)="confirm(c, 'publish')"
                  [attr.aria-label]="'Publicar ' + c.title"
                >
                  Publicar<app-icon name="arrow" />
                </button>
              }
              @if (c.status === "published") {
                <button
                  class="button ghost compact danger-text"
                  (click)="confirm(c, 'close')"
                  [attr.aria-label]="'Encerrar ' + c.title"
                >
                  Encerrar campanha
                </button>
              }
            </div>
          </article>
        }
      </div>
    }
    <p class="data-note">
      <app-icon name="info" />Somente campanhas publicadas são exibidas no
      público. Revise os detalhes antes de publicar.
    </p>
    @if (modal()) {
      <app-modal
        [title]="editingId ? 'Editar campanha' : 'Criar campanha'"
        [busy]="saving()"
        (closed)="modal.set(false)"
        ><form #form="ngForm" (ngSubmit)="save(form)" novalidate>
          <p class="muted">
            {{
              editingId
                ? "Revise as informações da iniciativa."
                : "A campanha será criada como rascunho, sem publicação automática."
            }}
            Campos com * são obrigatórios.
          </p>
          @if (formError()) {
            <div class="error-box" role="alert">{{ formError() }}</div>
          }
          <div class="field">
            <label for="campaign-title">Título *</label
            ><input
              id="campaign-title"
              name="title"
              [(ngModel)]="draft.title"
              required
              maxlength="160"
              #title="ngModel"
              [attr.aria-invalid]="
                form.submitted && title.invalid ? 'true' : null
              "
            />
            @if (form.submitted && title.invalid) {
              <span class="field-error">Informe o título.</span>
            }
          </div>
          <div class="field">
            <label for="campaign-description">Descrição *</label
            ><textarea
              id="campaign-description"
              name="description"
              [(ngModel)]="draft.description"
              required
              maxlength="3000"
              rows="3"
              #description="ngModel"
              [attr.aria-invalid]="
                form.submitted && description.invalid ? 'true' : null
              "
            ></textarea>
            @if (form.submitted && description.invalid) {
              <span class="field-error">Descreva a campanha.</span>
            }
          </div>
          <div class="form-grid">
            <div class="field">
              <label for="campaign-start">Data inicial *</label
              ><input
                id="campaign-start"
                name="start_date"
                type="date"
                [(ngModel)]="draft.start_date"
                required
                #start="ngModel"
                [attr.aria-invalid]="
                  form.submitted && start.invalid ? 'true' : null
                "
              />
              @if (form.submitted && start.invalid) {
                <span class="field-error">Informe a data inicial.</span>
              }
            </div>
            <div class="field">
              <label for="campaign-end">Data final *</label
              ><input
                id="campaign-end"
                name="end_date"
                type="date"
                [(ngModel)]="draft.end_date"
                required
                [min]="draft.start_date"
                #end="ngModel"
                [attr.aria-invalid]="
                  form.submitted &&
                  (end.invalid || draft.end_date < draft.start_date)
                    ? 'true'
                    : null
                "
              />
              @if (
                form.submitted &&
                (end.invalid || draft.end_date < draft.start_date)
              ) {
                <span class="field-error"
                  >Informe uma data igual ou posterior à inicial.</span
                >
              }
            </div>
          </div>
          <div class="field">
            <label for="campaign-location"
              >Local {{ draft.contact ? "(opcional)" : "*" }}</label
            ><input
              id="campaign-location"
              name="location"
              [(ngModel)]="draft.location"
              [required]="!draft.contact"
              maxlength="300"
              placeholder="Local de realização da campanha"
            />
          </div>
          <div class="field">
            <label for="campaign-contact"
              >Contato institucional
              {{ draft.location ? "(opcional)" : "*" }}</label
            ><input
              id="campaign-contact"
              name="contact"
              [(ngModel)]="draft.contact"
              [required]="!draft.location"
              maxlength="200"
              placeholder="E-mail ou telefone institucional"
            /><span class="hint"
              >Informe pelo menos um local ou contato institucional. Revise antes
              de publicar.</span
            >
          </div>
          <div class="field">
            <label for="campaign-items">Itens necessários *</label
            ><textarea
              id="campaign-items"
              name="needed_items"
              [(ngModel)]="draft.needed_items"
              required
              maxlength="2000"
              rows="2"
              #needed="ngModel"
              [attr.aria-invalid]="
                form.submitted && needed.invalid ? 'true' : null
              "
            ></textarea>
            @if (form.submitted && needed.invalid) {
              <span class="field-error">Informe os itens necessários.</span>
            }
          </div>
          <div class="modal-actions">
            <button
              class="button secondary"
              type="button"
              (click)="modal.set(false)"
              [disabled]="saving()"
            >
              Cancelar</button
            ><button class="button primary" type="submit" [disabled]="saving()">
              {{
                saving()
                  ? "Salvando…"
                  : editingId
                    ? "Salvar alterações"
                    : "Salvar rascunho"
              }}
            </button>
          </div>
        </form></app-modal
      >
    }
    @if (target(); as c) {
      <app-modal
        [title]="
          action === 'close' ? 'Encerrar campanha?' : 'Publicar campanha?'
        "
        [busy]="saving()"
        (closed)="target.set(null)"
        ><div class="confirm-content">
          <span class="confirm-icon"><app-icon name="campaign" /></span>
          <p>
            <strong>{{ c.title }}</strong>
          </p>
          <p class="muted">
            {{
              action === "close"
                ? "Ao encerrar, esta campanha deixará de aparecer na página pública. Os dados e as movimentações vinculadas serão mantidos."
                : "A campanha ficará visível sem login na página pública, com descrição, período, local, contato e itens necessários. Revise os dados antes de continuar."
            }}
          </p>
          @if (formError()) {
            <div class="error-box" role="alert">{{ formError() }}</div>
          }
        </div>
        <div class="modal-actions">
          <button
            class="button secondary"
            (click)="target.set(null)"
            [disabled]="saving()"
            data-autofocus
          >
            Cancelar</button
          ><button
            class="button"
            [class.danger]="action === 'close'"
            [class.primary]="action === 'publish'"
            (click)="transition(c)"
            [disabled]="saving()"
          >
            {{
              saving()
                ? "Atualizando…"
                : action === "close"
                  ? "Confirmar encerramento"
                  : "Confirmar publicação"
            }}
          </button>
        </div></app-modal
      >
    }`,
})
export class CampaignsPage implements OnInit {
  api = inject(Api);
  notice = inject(Notice);
  campaigns = signal<Campaign[]>([]);
  filter = signal("");
  visible = computed(() =>
    this.campaigns().filter(
      (c) => !this.filter() || c.status === this.filter(),
    ),
  );
  statuses = [
    { value: "", label: "Todas" },
    { value: "draft", label: "Rascunhos" },
    { value: "published", label: "Publicadas" },
    { value: "closed", label: "Encerradas" },
  ];
  loading = signal(true);
  error = signal("");
  modal = signal(false);
  saving = signal(false);
  formError = signal("");
  target = signal<Campaign | null>(null);
  action: "publish" | "close" = "publish";
  editingId: number | null = null;
  draft = this.blank();
  blank() {
    return {
      title: "",
      description: "",
      start_date: "",
      end_date: "",
      location: "",
      contact: "",
      needed_items: "",
    };
  }
  ngOnInit() {
    void this.load();
  }
  statusLabel(s: string) {
    return s === "draft"
      ? "Rascunho"
      : s === "published"
        ? "Publicada"
        : "Encerrada";
  }
  async load() {
    this.loading.set(true);
    this.error.set("");
    try {
      const r = await this.api.get<{ items: Campaign[] }>("/campaigns");
      this.campaigns.set(r.items || []);
    } catch (e) {
      this.error.set(errorText(e));
    } finally {
      this.loading.set(false);
    }
  }
  open(c?: Campaign) {
    this.editingId = c?.id ?? null;
    this.draft = c
      ? {
          title: c.title,
          description: c.description,
          start_date: c.start_date,
          end_date: c.end_date,
          location: c.location,
          contact: c.contact,
          needed_items: c.needed_items,
        }
      : this.blank();
    this.formError.set("");
    this.modal.set(true);
  }
  confirm(c: Campaign, action: "publish" | "close") {
    this.action = action;
    this.formError.set("");
    this.target.set(c);
  }
  async save(form: NgForm) {
    if (
      form.invalid ||
      this.draft.end_date < this.draft.start_date ||
      (!this.draft.location.trim() && !this.draft.contact.trim())
    ) {
      this.formError.set(
        "Confira os campos obrigatórios, o período e pelo menos um local ou contato.",
      );
      document
        .querySelector<HTMLElement>("dialog .ng-invalid:not(form)")
        ?.focus();
      return;
    }
    this.saving.set(true);
    this.formError.set("");
    try {
      await this.api.send(
        this.editingId ? "/campaigns/" + this.editingId : "/campaigns",
        this.draft,
        this.editingId ? "PUT" : "POST",
      );
      await this.load();
      this.modal.set(false);
      this.notice.show(
        this.editingId
          ? "Campanha atualizada."
          : "Rascunho criado. Revise e publique quando estiver pronto.",
      );
    } catch (e) {
      this.formError.set(errorText(e));
    } finally {
      this.saving.set(false);
    }
  }
  async transition(c: Campaign) {
    this.saving.set(true);
    this.formError.set("");
    try {
      await this.api.send("/campaigns/" + c.id + "/" + this.action);
      await this.load();
      this.target.set(null);
      this.notice.show(
        this.action === "close"
          ? "Campanha encerrada e removida da página pública."
          : "Campanha publicada na página pública.",
      );
    } catch (e) {
      this.formError.set(errorText(e));
    } finally {
      this.saving.set(false);
    }
  }
}
