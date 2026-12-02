import { Component, inject, signal, OnInit } from "@angular/core";
import { FormsModule, NgForm } from "@angular/forms";
import { Api, Volunteer, Notice, Icon, Modal, errorText, query } from "./core";
@Component({
  selector: "app-volunteers",
  standalone: true,
  imports: [FormsModule, Icon, Modal],
  template: `<div class="page-heading">
      <div>
        <span class="eyebrow">PESSOAS QUE FAZEM PARTE</span>
        <h1>Voluntários</h1>
        <p class="muted">
          Organize disponibilidades e mantenha os vínculos em dia.
        </p>
      </div>
      <button class="button primary" (click)="open()">
        <app-icon name="plus" />Cadastrar voluntário
      </button>
    </div>
    <section class="panel">
      <div class="panel-heading">
        <div>
          <h2>Rede de voluntários</h2>
          <p class="small muted">
            Cadastros de participação, sem criação de conta de acesso.
          </p>
        </div>
        <span class="badge neutral">RF05 · Pessoas</span>
      </div>
      <form class="filter-bar" (ngSubmit)="load()">
        <div class="field search-field">
          <label for="volunteer-search">Pesquisar voluntário</label>
          <div class="input-icon">
            <app-icon name="search" /><input
              id="volunteer-search"
              name="q"
              [(ngModel)]="q"
              placeholder="Nome, contato ou disponibilidade"
              maxlength="120"
            />
          </div>
        </div>
        <div class="field">
          <label for="volunteer-status">Situação</label
          ><select id="volunteer-status" name="status" [(ngModel)]="status">
            <option value="">Todas as situações</option>
            <option value="active">Ativos</option>
            <option value="inactive">Inativos</option>
          </select>
        </div>
        <button type="submit" class="button secondary" [disabled]="loading()">
          Pesquisar</button
        ><button class="text-button" type="button" (click)="clear()">
          Limpar
        </button>
      </form>
      @if (loading()) {
        <p class="loading" role="status">Carregando voluntários…</p>
      } @else if (error()) {
        <div class="error-box" role="alert">
          {{ error()
          }}<button class="button secondary" (click)="load()">
            Tentar novamente
          </button>
        </div>
      } @else if (!volunteers().length) {
        <div class="empty">
          <app-icon name="users" />
          <h3>Nenhum voluntário encontrado</h3>
          <p>Revise a pesquisa ou cadastre um novo voluntário.</p>
        </div>
      } @else {
        <div
          class="table-scroll"
          role="region"
          tabindex="0"
          aria-label="Lista de voluntários"
        >
          <table>
            <caption class="sr-only">
              Voluntários cadastrados
            </caption>
            <thead>
              <tr>
                <th scope="col">Nome</th>
                <th scope="col">Contato</th>
                <th scope="col">Disponibilidade</th>
                <th scope="col">Situação</th>
                <th scope="col">Ações</th>
              </tr>
            </thead>
            <tbody>
              @for (v of volunteers(); track v.id) {
                <tr>
                  <td>
                    <span class="person-cell"
                      ><span class="avatar small-avatar" aria-hidden="true">{{
                        initials(v.name)
                      }}</span
                      ><strong>{{ v.name }}</strong></span
                    >
                  </td>
                  <td>{{ v.contact || "Não informado" }}</td>
                  <td>{{ v.availability || "Não informada" }}</td>
                  <td>
                    <span
                      class="badge"
                      [class.neutral]="v.status === 'inactive'"
                      >{{ v.status === "active" ? "Ativo" : "Inativo" }}</span
                    >
                  </td>
                  <td>
                    <div class="row-actions">
                      <button
                        class="button ghost compact"
                        (click)="open(v)"
                        [attr.aria-label]="'Editar voluntário ' + v.name"
                      >
                        <app-icon name="edit" />Editar</button
                      ><button
                        class="text-button small"
                        [class.danger-text]="v.status === 'active'"
                        (click)="confirm(v)"
                        [attr.aria-label]="
                          (v.status === 'active' ? 'Inativar ' : 'Reativar ') +
                          v.name
                        "
                      >
                        {{ v.status === "active" ? "Inativar" : "Reativar" }}
                      </button>
                    </div>
                  </td>
                </tr>
              }
            </tbody>
          </table>
        </div>
      }
      <div class="panel-foot">
        <span class="small muted"
          >{{ volunteers().length }} cadastro(s) no resultado da consulta</span
        >
      </div>
    </section>
    <div class="help-note inline-help">
      <app-icon name="info" />
      <div>
        <strong>Somente o necessário.</strong>
        <p>
          Nome, contato, disponibilidade e situação. Não registre CPF, endereço
          ou dados sensíveis. Compartilhe contatos somente com autorização.
        </p>
      </div>
    </div>
    @if (modal()) {
      <app-modal
        [title]="editingId ? 'Editar voluntário' : 'Cadastrar voluntário'"
        [busy]="saving()"
        (closed)="modal.set(false)"
        ><form #form="ngForm" (ngSubmit)="save(form)" novalidate>
          <p class="muted">
            Campos com * são obrigatórios. Este cadastro não cria uma conta de
            acesso.
          </p>
          @if (formError()) {
            <div class="error-box" role="alert">{{ formError() }}</div>
          }
          <div class="field">
            <label for="volunteer-name">Nome *</label
            ><input
              id="volunteer-name"
              name="name"
              [(ngModel)]="draft.name"
              required
              maxlength="160"
              #name="ngModel"
              [attr.aria-invalid]="
                form.submitted && name.invalid ? 'true' : null
              "
            />
            @if (form.submitted && name.invalid) {
              <span class="field-error">Informe o nome.</span>
            }
          </div>
          <div class="field">
            <label for="volunteer-contact">Contato</label
            ><input
              id="volunteer-contact"
              name="contact"
              [(ngModel)]="draft.contact"
              maxlength="200"
              placeholder="E-mail ou telefone"
            /><span class="hint"
              >Informe um contato autorizado para a organização do voluntariado.</span
            >
          </div>
          <div class="field">
            <label for="volunteer-availability">Disponibilidade</label
            ><textarea
              id="volunteer-availability"
              name="availability"
              [(ngModel)]="draft.availability"
              maxlength="500"
              rows="3"
              placeholder="Dias e horários disponíveis"
            ></textarea>
          </div>
          @if (editingId) {
            <p class="hint">
              Situação atual:
              <strong>{{
                draft.status === "active" ? "Ativo" : "Inativo"
              }}</strong
              >. Para alterar a situação, use a ação correspondente na lista.
            </p>
          }
          <div class="modal-actions">
            <button
              class="button secondary"
              type="button"
              (click)="modal.set(false)"
              [disabled]="saving()"
            >
              Cancelar</button
            ><button class="button primary" type="submit" [disabled]="saving()">
              {{ saving() ? "Salvando…" : "Salvar voluntário" }}
            </button>
          </div>
        </form></app-modal
      >
    }
    @if (target(); as v) {
      <app-modal
        [title]="
          v.status === 'active'
            ? 'Inativar voluntário?'
            : 'Reativar voluntário?'
        "
        [busy]="saving()"
        (closed)="target.set(null)"
        ><div class="confirm-content">
          <span class="confirm-icon"><app-icon name="users" /></span>
          <p>
            Você está prestes a
            {{ v.status === "active" ? "inativar" : "reativar" }}
            <strong>{{ v.name }}</strong
            >.
          </p>
          <p class="muted">
            {{
              v.status === "active"
                ? "O cadastro e seu histórico serão mantidos. Você poderá reativá-lo depois."
                : "O cadastro voltará à lista de voluntários ativos."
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
            [class.danger]="v.status === 'active'"
            [class.primary]="v.status === 'inactive'"
            [disabled]="saving()"
            (click)="toggle(v)"
          >
            {{
              saving()
                ? "Atualizando…"
                : v.status === "active"
                  ? "Confirmar inativação"
                  : "Confirmar reativação"
            }}
          </button>
        </div></app-modal
      >
    }`,
})
export class VolunteersPage implements OnInit {
  api = inject(Api);
  notice = inject(Notice);
  volunteers = signal<Volunteer[]>([]);
  loading = signal(true);
  error = signal("");
  q = "";
  status = "";
  modal = signal(false);
  target = signal<Volunteer | null>(null);
  saving = signal(false);
  formError = signal("");
  editingId: number | null = null;
  draft = {
    name: "",
    contact: "",
    availability: "",
    status: "active" as "active" | "inactive",
  };
  ngOnInit() {
    void this.load();
  }
  initials(n: string) {
    return n
      .split(" ")
      .slice(0, 2)
      .map((s) => s[0])
      .join("")
      .toUpperCase();
  }
  clear() {
    this.q = "";
    this.status = "";
    void this.load();
  }
  async load() {
    this.loading.set(true);
    this.error.set("");
    try {
      const r = await this.api.get<{ items: Volunteer[] }>(
        "/volunteers?" + query({ q: this.q, status: this.status }),
      );
      this.volunteers.set(r.items || []);
    } catch (e) {
      this.error.set(errorText(e));
    } finally {
      this.loading.set(false);
    }
  }
  open(v?: Volunteer) {
    this.editingId = v?.id ?? null;
    this.draft = v
      ? {
          name: v.name,
          contact: v.contact,
          availability: v.availability,
          status: v.status,
        }
      : { name: "", contact: "", availability: "", status: "active" };
    this.formError.set("");
    this.modal.set(true);
  }
  confirm(v: Volunteer) {
    this.formError.set("");
    this.target.set(v);
  }
  async save(form: NgForm) {
    if (form.invalid || !this.draft.name.trim()) {
      this.formError.set("Informe o nome do voluntário.");
      document.getElementById("volunteer-name")?.focus();
      return;
    }
    this.saving.set(true);
    this.formError.set("");
    try {
      const payload = this.editingId
        ? this.draft
        : {
            name: this.draft.name,
            contact: this.draft.contact,
            availability: this.draft.availability,
          };
      await this.api.send(
        this.editingId ? "/volunteers/" + this.editingId : "/volunteers",
        payload,
        this.editingId ? "PUT" : "POST",
      );
      await this.load();
      this.modal.set(false);
      this.notice.show(
        this.editingId
          ? "Cadastro do voluntário atualizado."
          : "Voluntário cadastrado, sem criação de conta de acesso.",
      );
    } catch (e) {
      this.formError.set(errorText(e));
    } finally {
      this.saving.set(false);
    }
  }
  async toggle(v: Volunteer) {
    this.saving.set(true);
    this.formError.set("");
    try {
      await this.api.send(
        "/volunteers/" + v.id,
        {
          name: v.name,
          contact: v.contact,
          availability: v.availability,
          status: v.status === "active" ? "inactive" : "active",
        },
        "PUT",
      );
      await this.load();
      this.target.set(null);
      this.notice.show(
        v.status === "active"
          ? "Voluntário inativado. O cadastro foi mantido."
          : "Voluntário reativado.",
      );
    } catch (e) {
      this.formError.set(errorText(e));
    } finally {
      this.saving.set(false);
    }
  }
}
