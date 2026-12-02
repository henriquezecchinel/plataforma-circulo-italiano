import { Component, inject, signal, OnInit } from "@angular/core";
import { CommonModule } from "@angular/common";
import { FormsModule, NgForm } from "@angular/forms";
import { RouterLink, ActivatedRoute } from "@angular/router";
import {
  Api,
  Item,
  Campaign,
  Movement,
  Page,
  Notice,
  Icon,
  Modal,
  errorText,
  query,
} from "./core";
import { MovementTable } from "./shared";
@Component({
  selector: "app-stock",
  standalone: true,
  imports: [CommonModule, FormsModule, RouterLink, Icon, MovementTable],
  template: `<div class="page-heading">
      <div>
        <span class="eyebrow">TRANSPARÊNCIA EM CADA ETAPA</span>
        <h1>Estoque e histórico</h1>
        <p class="muted">
          Saldos por item. Rastreabilidade em cada movimentação.
        </p>
      </div>
      <a class="button primary" routerLink="/admin/movimentacoes"
        ><app-icon name="plus" />Registrar movimentação</a
      >
    </div>
    <section class="panel">
      <div class="panel-heading">
        <div>
          <h2>Saldo atual</h2>
          <p class="muted small">
            Saldo total por item e unidade, independente do período do
            histórico.
          </p>
        </div>
        <span class="badge neutral">Estoque atual</span>
      </div>
      <form class="filter-bar" (ngSubmit)="loadStock()">
        <div class="field search-field">
          <label for="stock-q">Buscar item</label>
          <div class="input-icon">
            <app-icon name="search" /><input
              id="stock-q"
              name="stockQ"
              [(ngModel)]="stockQ"
              placeholder="Nome do item"
              maxlength="120"
            />
          </div>
        </div>
        <div class="field">
          <label for="stock-category">Categoria do estoque</label
          ><select
            id="stock-category"
            name="stockCategory"
            [(ngModel)]="stockCategory"
          >
            <option value="">Todas as categorias</option>
            @for (c of categories(); track c) {
              <option [value]="c">{{ c }}</option>
            }
          </select>
        </div>
        <button
          class="button secondary"
          [disabled]="stockLoading()"
          type="submit"
        >
          Filtrar estoque
        </button>
      </form>
      @if (stockLoading()) {
        <p class="loading" role="status">Consultando saldos…</p>
      } @else if (stockError()) {
        <div class="error-box" role="alert">
          {{ stockError()
          }}<button class="button secondary" (click)="loadStock()">
            Tentar novamente
          </button>
        </div>
      } @else if (!stock().length) {
        <div class="empty">
          <app-icon name="box" />
          <h3>Nenhum item encontrado</h3>
          <p>
            Revise os filtros ou registre um novo item em Doações e destinações.
          </p>
        </div>
      } @else {
        <div
          class="table-scroll"
          tabindex="0"
          role="region"
          aria-label="Saldo atual por item"
        >
          <table>
            <caption class="sr-only">
              Saldos atuais, separados por unidade
            </caption>
            <thead>
              <tr>
                <th scope="col">Item</th>
                <th scope="col">Categoria</th>
                <th scope="col" class="numeric">Saldo atual</th>
                <th scope="col">Situação</th>
              </tr>
            </thead>
            <tbody>
              @for (i of stock(); track i.id) {
                <tr>
                  <td>
                    <strong>{{ i.name }}</strong>
                  </td>
                  <td>{{ i.category }}</td>
                  <td class="numeric nowrap">
                    <strong>{{ i.balance | number: "1.0-3" }}</strong>
                    <span class="muted">{{ i.unit }}</span>
                  </td>
                  <td>
                    <span class="badge" [class.neutral]="i.balance === 0">{{
                      i.balance > 0 ? "Disponível" : "Sem saldo"
                    }}</span>
                  </td>
                </tr>
              }
            </tbody>
          </table>
        </div>
      }
    </section>
    <section class="panel history-panel">
      <div class="panel-heading">
        <div>
          <h2>Histórico de movimentações</h2>
          <p class="muted small">
            Registros permanentes de entradas e destinações.
          </p>
        </div>
        <span class="badge neutral">Sem exclusão de registros</span>
      </div>
      <form
        class="filter-bar history-filters"
        #form="ngForm"
        (ngSubmit)="filterHistory()"
      >
        <div class="field">
          <label for="history-from">Data inicial</label
          ><input
            id="history-from"
            type="date"
            name="from"
            [(ngModel)]="from"
          />
        </div>
        <div class="field">
          <label for="history-to">Data final</label
          ><input id="history-to" type="date" name="to" [(ngModel)]="to" />
        </div>
        <div class="field">
          <label for="history-category">Categoria do histórico</label
          ><select id="history-category" name="category" [(ngModel)]="category">
            <option value="">Todas</option>
            @for (c of categories(); track c) {
              <option [value]="c">{{ c }}</option>
            }
          </select>
        </div>
        <div class="field">
          <label for="history-item">Item do histórico</label
          ><select id="history-item" name="item" [(ngModel)]="itemId">
            <option value="">Todos os itens</option>
            @for (i of allItems(); track i.id) {
              <option [value]="i.id">{{ i.name }}</option>
            }
          </select>
        </div>
        <div class="field">
          <label for="history-type">Tipo de movimentação</label
          ><select id="history-type" name="type" [(ngModel)]="type">
            <option value="">Todos</option>
            <option value="entry">Entradas</option>
            <option value="exit">Saídas</option>
          </select>
        </div>
        <div class="filter-actions">
          <button class="button secondary" type="submit" [disabled]="loading()">
            Aplicar filtros</button
          ><button class="text-button" type="button" (click)="clear()">
            Limpar
          </button>
        </div>
      </form>
      @if (loading()) {
        <div class="loading" role="status">Consultando histórico…</div>
      } @else if (error()) {
        <div class="error-box" role="alert">
          {{ error()
          }}<button class="button secondary" (click)="loadHistory()">
            Tentar novamente
          </button>
        </div>
      } @else if (!history().length) {
        <div class="empty">
          <app-icon name="arrows" />
          <h3>Nenhuma movimentação neste filtro</h3>
          <p>
            Experimente outro período ou limpe os filtros para ver os registros.
          </p>
        </div>
      } @else {
        <app-movement-table [items]="history()" />
      }
      <div class="pagination">
        <span class="muted small" aria-live="polite"
          >{{ total() }} registro(s) · Página {{ page() }} de
          {{ pages() }}</span
        >
        <div>
          <button
            class="button secondary compact"
            [disabled]="page() <= 1 || loading()"
            (click)="changePage(-1)"
          >
            Anterior</button
          ><button
            class="button secondary compact"
            [disabled]="page() >= pages() || loading()"
            (click)="changePage(1)"
          >
            Próxima
          </button>
        </div>
      </div>
    </section>
    <p class="data-note">
      <app-icon name="info" />Os filtros do histórico não alteram os saldos
      atuais exibidos acima.
    </p>`,
})
export class StockPage implements OnInit {
  api = inject(Api);
  stock = signal<Item[]>([]);
  allItems = signal<Item[]>([]);
  history = signal<Movement[]>([]);
  stockLoading = signal(true);
  loading = signal(true);
  stockError = signal("");
  error = signal("");
  page = signal(1);
  total = signal(0);
  stockQ = "";
  stockCategory = "";
  from = "";
  to = "";
  category = "";
  itemId = "";
  type = "";
  categories() {
    return [...new Set(this.allItems().map((i) => i.category))].sort();
  }
  pages() {
    return Math.max(1, Math.ceil(this.total() / 20));
  }
  ngOnInit() {
    this.api
      .get<{ items: Item[] }>("/items")
      .then((r) => this.allItems.set(r.items || []))
      .catch((e) => this.stockError.set(errorText(e)));
    void this.loadStock();
    void this.loadHistory();
  }
  async loadStock() {
    this.stockLoading.set(true);
    this.stockError.set("");
    try {
      const r = await this.api.get<{ items: Item[] }>(
        "/stock?" + query({ q: this.stockQ, category: this.stockCategory }),
      );
      this.stock.set(r.items || []);
    } catch (e) {
      this.stockError.set(errorText(e));
    } finally {
      this.stockLoading.set(false);
    }
  }
  filterHistory() {
    this.page.set(1);
    void this.loadHistory();
  }
  clear() {
    this.from = "";
    this.to = "";
    this.category = "";
    this.itemId = "";
    this.type = "";
    this.filterHistory();
  }
  changePage(delta: number) {
    this.page.update((p) => p + delta);
    void this.loadHistory();
  }
  async loadHistory() {
    if (this.from && this.to && this.from > this.to) {
      this.error.set(
        "A data final deve ser igual ou posterior à data inicial.",
      );
      return;
    }
    this.loading.set(true);
    this.error.set("");
    try {
      const r = await this.api.get<Page<Movement>>(
        "/movements?" +
          query({
            from: this.from,
            to: this.to,
            category: this.category,
            item_id: this.itemId,
            type: this.type,
            page: this.page(),
            page_size: 20,
          }),
      );
      this.history.set(r.items || []);
      this.total.set(r.total);
      this.page.set(r.page);
    } catch (e) {
      this.error.set(errorText(e));
    } finally {
      this.loading.set(false);
    }
  }
}
@Component({
  selector: "app-movements",
  standalone: true,
  imports: [CommonModule, FormsModule, RouterLink, Icon, Modal, MovementTable],
  template: `<div class="page-heading">
      <div>
        <span class="eyebrow">CADA GESTO, UM REGISTRO</span>
        <h1>Doações e destinações</h1>
        <p class="muted">
          Registre o que chega e o caminho de cada contribuição.
        </p>
      </div>
      <a class="button secondary" routerLink="/admin/estoque"
        ><app-icon name="box" />Consultar estoque</a
      >
    </div>
    @if (loadError()) {
      <div class="error-box" role="alert">
        {{ loadError()
        }}<button class="button secondary" (click)="load()">
          Tentar novamente
        </button>
      </div>
    }
    <div class="form-with-aside">
      <section class="panel movement-form">
        <div class="panel-heading">
          <div>
            <h2>Nova movimentação</h2>
            <p class="muted small">Campos com * são obrigatórios.</p>
          </div>
          <span class="badge neutral">RF02 / RF03</span>
        </div>
        <div class="segment" aria-label="Tipo de movimentação">
          <button
            type="button"
            [attr.aria-pressed]="type === 'entry'"
            [class.active]="type === 'entry'"
            (click)="changeType('entry')"
          >
            <app-icon name="plus" />Entrada de doação</button
          ><button
            type="button"
            [attr.aria-pressed]="type === 'exit'"
            [class.active]="type === 'exit'"
            (click)="changeType('exit')"
          >
            <app-icon name="arrow" />Saída / destinação
          </button>
        </div>
        <form
          #form="ngForm"
          class="padded-form"
          (ngSubmit)="save(form)"
          novalidate
        >
          @if (error()) {
            <div class="error-box" role="alert">{{ error() }}</div>
          }
          <div class="field">
            <div class="label-row">
              <label for="movement-item">Item *</label
              ><button
                type="button"
                class="text-button small"
                (click)="openItem()"
              >
                <app-icon name="plus" />Cadastrar item
              </button>
            </div>
            <select
              id="movement-item"
              name="item"
              [(ngModel)]="itemId"
              required
              #itemControl="ngModel"
              [attr.aria-invalid]="
                form.submitted && itemControl.invalid ? 'true' : null
              "
            >
              <option [ngValue]="null">Selecione o item</option>
              @for (i of items(); track i.id) {
                <option [ngValue]="i.id">{{ i.name }} · {{ i.unit }}</option>
              }
            </select>
            @if (form.submitted && itemControl.invalid) {
              <span class="field-error">Selecione um item.</span>
            }
          </div>
          <div class="form-grid">
            <div class="field">
              <label for="movement-category">Categoria do item</label
              ><input
                id="movement-category"
                [value]="selected()?.category || 'Selecione um item'"
                readonly
              />
            </div>
            <div class="field">
              <label for="movement-unit">Unidade do item</label
              ><input
                id="movement-unit"
                [value]="selected()?.unit || 'Selecione um item'"
                readonly
              />
            </div>
            <div class="field">
              <label for="movement-quantity">Quantidade *</label
              ><input
                id="movement-quantity"
                name="quantity"
                type="number"
                [(ngModel)]="quantity"
                required
                min="0.001"
                max="1000000000"
                step="0.001"
                inputmode="decimal"
                #quantityControl="ngModel"
                [attr.aria-invalid]="
                  form.submitted && quantityControl.invalid ? 'true' : null
                "
                aria-describedby="quantity-hint"
              /><span class="hint" id="quantity-hint"
                >Quantidade positiva, até 3 casas decimais.</span
              >
              @if (form.submitted && quantityControl.invalid) {
                <span class="field-error"
                  >Informe uma quantidade maior que zero.</span
                >
              }
            </div>
            <div class="field">
              <label for="movement-date">Data da movimentação *</label
              ><input
                id="movement-date"
                name="date"
                type="date"
                [(ngModel)]="date"
                required
                #dateControl="ngModel"
                [attr.aria-invalid]="
                  form.submitted && dateControl.invalid ? 'true' : null
                "
              />
              @if (form.submitted && dateControl.invalid) {
                <span class="field-error">Informe uma data válida.</span>
              }
            </div>
          </div>
          @if (type === "entry") {
            <div class="field">
              <label for="movement-donor"
                >Identificação do doador
                <span class="optional">(opcional)</span></label
              ><input
                id="movement-donor"
                name="donor"
                [(ngModel)]="donor"
                maxlength="200"
                placeholder="Deixe em branco para doação anônima"
              /><span class="hint"
                >Não informe dados sensíveis. O doador pode permanecer anônimo.</span
              >
            </div>
          } @else {
            <div class="field">
              <label for="movement-campaign">Campanha de destinação</label
              ><select
                id="movement-campaign"
                name="campaign"
                [(ngModel)]="campaignId"
              >
                <option [ngValue]="null">
                  Sem campanha · informar finalidade abaixo
                </option>
                @for (c of campaigns(); track c.id) {
                  <option [ngValue]="c.id">{{ c.title }}</option>
                }
              </select>
            </div>
            <div class="field">
              <label for="movement-purpose"
                >Finalidade {{ campaignId ? "(opcional)" : "*" }}</label
              ><input
                id="movement-purpose"
                name="purpose"
                [(ngModel)]="purpose"
                [required]="!campaignId"
                maxlength="500"
                placeholder="Finalidade da saída"
                #purposeControl="ngModel"
                [attr.aria-invalid]="
                  form.submitted && purposeControl.invalid ? 'true' : null
                "
              />
              @if (form.submitted && purposeControl.invalid) {
                <span class="field-error"
                  >Informe a finalidade ou selecione uma campanha.</span
                >
              }
            </div>
          }
          <div class="field">
            <label for="movement-notes"
              >Observação <span class="optional">(opcional)</span></label
            ><textarea
              id="movement-notes"
              name="notes"
              [(ngModel)]="notes"
              maxlength="1000"
              rows="3"
            ></textarea>
          </div>
          <div class="form-footer">
            <span class="small muted">O responsável é obtido da sessão.</span
            ><button
              class="button primary"
              type="submit"
              [disabled]="saving() || loading()"
            >
              {{
                saving()
                  ? "Registrando…"
                  : type === "entry"
                    ? "Registrar entrada"
                    : "Registrar saída"
              }}<app-icon name="check" />
            </button>
          </div>
        </form>
      </section>
      <aside class="movement-aside">
        <section class="panel balance-preview">
          <span class="metric-icon"><app-icon name="box" /></span>
          <h2>Saldo do item</h2>
          @if (selected(); as i) {
            <strong class="balance-number"
              >{{ i.balance | number: "1.0-3" }}
              <span>{{ i.unit }}</span></strong
            >
            <p>{{ i.name }}</p>
            <span class="badge" [class.neutral]="i.balance === 0">{{
              i.balance > 0 ? "Disponível em estoque" : "Sem saldo"
            }}</span>
          } @else {
            <p class="muted">
              Selecione um item para consultar seu saldo atual.
            </p>
          }
        </section>
        <div class="help-note">
          <app-icon name="info" />
          <div>
            <strong>{{
              type === "entry"
                ? "Doar também pode ser anônimo."
                : "Destinar com responsabilidade."
            }}</strong>
            <p>
              {{
                type === "entry"
                  ? "Não é obrigatório identificar o doador. Categoria e unidade acompanham o item cadastrado."
                  : "A saída precisa de finalidade ou campanha. O servidor valida o saldo e não permite estoque negativo."
              }}
            </p>
            <p>
              Movimentações registradas não podem ser alteradas ou apagadas.
            </p>
          </div>
        </div>
      </aside>
    </div>
    <section class="panel history-panel">
      <div class="panel-heading">
        <div>
          <h2>Registros recentes</h2>
          <p class="small muted">
            Confira as últimas movimentações persistidas.
          </p>
        </div>
        <a class="text-link" routerLink="/admin/estoque"
          >Histórico completo<app-icon name="arrow"
        /></a>
      </div>
      @if (loading()) {
        <p class="loading" role="status">Carregando dados…</p>
      } @else if (recent().length) {
        <app-movement-table [items]="recent()" />
      } @else {
        <div class="empty">
          <h3>Ainda não há registros</h3>
          <p>Use o formulário para registrar uma entrada.</p>
        </div>
      }
    </section>
    @if (itemModal()) {
      <app-modal
        title="Cadastrar item"
        [busy]="savingItem()"
        (closed)="itemModal.set(false)"
        ><form #itemForm="ngForm" (ngSubmit)="saveItem(itemForm)" novalidate>
          <p class="muted">
            A unidade e a categoria serão vinculadas a este item. Campos com *
            são obrigatórios.
          </p>
          @if (itemError()) {
            <div class="error-box" role="alert">{{ itemError() }}</div>
          }
          <div class="field">
            <label for="new-item-name">Nome do item *</label
            ><input
              id="new-item-name"
              name="name"
              [(ngModel)]="itemDraft.name"
              required
              maxlength="120"
            />
          </div>
          <div class="form-grid">
            <div class="field">
              <label for="new-item-category">Categoria *</label
              ><input
                id="new-item-category"
                name="category"
                [(ngModel)]="itemDraft.category"
                required
                maxlength="80"
              />
            </div>
            <div class="field">
              <label for="new-item-unit">Unidade *</label
              ><input
                id="new-item-unit"
                name="unit"
                [(ngModel)]="itemDraft.unit"
                required
                maxlength="20"
                placeholder="Unidade de medida"
              />
            </div>
          </div>
          @if (itemForm.submitted && itemForm.invalid) {
            <p class="field-error">Preencha nome, categoria e unidade.</p>
          }
          <div class="modal-actions">
            <button
              class="button secondary"
              type="button"
              [disabled]="savingItem()"
              (click)="itemModal.set(false)"
            >
              Cancelar</button
            ><button
              class="button primary"
              type="submit"
              [disabled]="savingItem()"
            >
              {{ savingItem() ? "Salvando…" : "Salvar item" }}
            </button>
          </div>
        </form></app-modal
      >
    }`,
})
export class MovementsPage implements OnInit {
  api = inject(Api);
  notice = inject(Notice);
  route = inject(ActivatedRoute);
  items = signal<Item[]>([]);
  campaigns = signal<Campaign[]>([]);
  recent = signal<Movement[]>([]);
  loading = signal(true);
  loadError = signal("");
  saving = signal(false);
  error = signal("");
  type: "entry" | "exit" = "entry";
  itemId: number | null = null;
  quantity: number | null = null;
  date = "";
  donor = "";
  notes = "";
  purpose = "";
  campaignId: number | null = null;
  itemModal = signal(false);
  savingItem = signal(false);
  itemError = signal("");
  itemDraft = { name: "", category: "", unit: "" };
  selected() {
    return this.items().find((i) => i.id === this.itemId);
  }
  ngOnInit() {
    if (this.route.snapshot.queryParamMap.get("type") === "exit")
      this.type = "exit";
    void this.load();
  }
  changeType(type: "entry" | "exit") {
    this.type = type;
    this.error.set("");
  }
  async load() {
    this.loading.set(true);
    this.loadError.set("");
    try {
      const [items, campaigns, movements] = await Promise.all([
        this.api.get<{ items: Item[] }>("/items"),
        this.api.get<{ items: Campaign[] }>("/campaigns"),
        this.api.get<Page<Movement>>("/movements?page=1&page_size=5"),
      ]);
      this.items.set(items.items || []);
      this.campaigns.set(
        (campaigns.items || []).filter((c) => c.status === "published"),
      );
      this.recent.set(movements.items || []);
    } catch (e) {
      this.loadError.set(errorText(e));
    } finally {
      this.loading.set(false);
    }
  }
  async save(form: NgForm) {
    if (form.invalid) {
      this.error.set(
        "Confira os campos obrigatórios e a quantidade informada.",
      );
      document
        .querySelector<HTMLElement>(".padded-form .ng-invalid:not(form)")
        ?.focus();
      return;
    }
    this.saving.set(true);
    this.error.set("");
    try {
      await this.api.send<Movement>("/movements", {
        type: this.type,
        item_id: this.itemId,
        quantity: this.quantity,
        date: this.date,
        donor: this.type === "entry" ? this.donor : "",
        notes: this.notes,
        purpose: this.type === "exit" ? this.purpose : "",
        campaign_id: this.type === "exit" ? this.campaignId : null,
      });
      const currentItem = this.itemId;
      form.resetForm({
        item: currentItem,
        quantity: null,
        date: "",
        donor: "",
        notes: "",
        purpose: "",
        campaign: null,
      });
      this.itemId = currentItem;
      this.quantity = null;
      this.date = "";
      this.donor = "";
      this.notes = "";
      this.purpose = "";
      this.campaignId = null;
      await this.load();
      this.notice.show(
        this.type === "entry"
          ? "Entrada registrada. O saldo foi atualizado."
          : "Destinação registrada. O saldo foi atualizado.",
      );
    } catch (e) {
      this.error.set(errorText(e));
    } finally {
      this.saving.set(false);
    }
  }
  openItem() {
    this.itemDraft = { name: "", category: "", unit: "" };
    this.itemError.set("");
    this.itemModal.set(true);
  }
  async saveItem(form: NgForm) {
    if (form.invalid) {
      this.itemError.set("Preencha os campos obrigatórios.");
      return;
    }
    this.savingItem.set(true);
    this.itemError.set("");
    try {
      const item = await this.api.send<Item>("/items", this.itemDraft);
      await this.load();
      this.itemId = item.id;
      this.itemModal.set(false);
      this.notice.show(
        "Item cadastrado. Registre uma entrada para adicionar saldo.",
      );
    } catch (e) {
      this.itemError.set(errorText(e));
    } finally {
      this.savingItem.set(false);
    }
  }
}
