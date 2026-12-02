import { Component, inject, signal, OnInit } from "@angular/core";
import { CommonModule } from "@angular/common";
import { RouterLink } from "@angular/router";
import { Api, Dashboard, Icon, errorText } from "./core";
import { MovementTable } from "./shared";
@Component({
  selector: "app-dashboard",
  standalone: true,
  imports: [CommonModule, RouterLink, Icon, MovementTable],
  template: `<div class="page-heading">
      <div>
        <span class="eyebrow">ACOMPANHAMENTO SOLIDÁRIO</span>
        <h1>Visão geral</h1>
        <p class="muted">Tudo em seu lugar, para cuidar do que importa.</p>
      </div>
      <a class="button primary" routerLink="/admin/movimentacoes"
        ><app-icon name="plus" />Registrar movimentação</a
      >
    </div>
    @if (loading()) {
      <div class="loading" role="status">Consultando indicadores…</div>
    } @else if (error()) {
      <div class="error-box" role="alert">
        {{ error()
        }}<button class="button secondary" (click)="load()">
          Tentar novamente
        </button>
      </div>
    } @else if (data(); as d) {
      <div class="metrics">
        <article class="metric">
          <span class="metric-icon"><app-icon name="box" /></span
          ><span>Itens com saldo</span
          ><strong>{{ d.items_in_stock | number }}</strong
          ><small>Tipos de item disponíveis</small>
        </article>
        <article class="metric">
          <span class="metric-icon"><app-icon name="arrows" /></span
          ><span>Movimentações</span
          ><strong>{{ d.movements_count | number }}</strong
          ><small>Entradas e destinações registradas</small>
        </article>
        <article class="metric">
          <span class="metric-icon"><app-icon name="users" /></span
          ><span>Voluntários ativos</span
          ><strong>{{ d.active_volunteers | number }}</strong
          ><small>Cadastros em situação ativa</small>
        </article>
        <article class="metric">
          <span class="metric-icon"><app-icon name="campaign" /></span
          ><span>Campanhas publicadas</span
          ><strong>{{ d.published_campaigns | number }}</strong
          ><small>Visíveis na página pública</small>
        </article>
      </div>
      <section class="welcome-panel">
        <div>
          <span class="eyebrow">CADA REGISTRO FAZ DIFERENÇA</span>
          <h2>Organização que vira cuidado.</h2>
          <p>
            Acompanhe o que chega, registre as destinações e mantenha as
            iniciativas conectadas.
          </p>
          <a class="text-link" routerLink="/admin/guia"
            >Conhecer o guia de uso<app-icon name="arrow"
          /></a>
        </div>
        <div class="welcome-art" aria-hidden="true">
          <app-icon name="heart" /><span></span>
        </div>
      </section>
      <section class="panel">
        <div class="panel-heading">
          <div>
            <h2>Últimas movimentações</h2>
            <p class="muted small">
              Registros recentes · quantidades na unidade de cada item
            </p>
          </div>
          <a class="text-link" routerLink="/admin/estoque"
            >Ver histórico<app-icon name="arrow"
          /></a>
        </div>
        @if (d.recent_movements.length) {
          <app-movement-table [items]="d.recent_movements" />
        } @else {
          <div class="empty">
            <app-icon name="arrows" />
            <h3>Ainda não há movimentações</h3>
            <p>Registre a primeira entrada para iniciar o acompanhamento.</p>
          </div>
        }
      </section>
      <div class="quick-grid">
        <a class="quick-card" routerLink="/admin/voluntarios"
          ><span class="metric-icon"><app-icon name="users" /></span>
          <div>
            <strong>Pessoas que fazem parte</strong>
            <p>Organize cadastros e disponibilidades.</p>
          </div>
          <app-icon name="arrow" /></a
        ><a class="quick-card" routerLink="/admin/campanhas"
          ><span class="metric-icon"><app-icon name="campaign" /></span>
          <div>
            <strong>Iniciativas em movimento</strong>
            <p>Prepare e acompanhe suas campanhas.</p>
          </div>
          <app-icon name="arrow"
        /></a>
      </div>
    }
    <p class="data-note">
      <app-icon name="info" />Indicadores consultados na API. Não há soma de
      quantidades de unidades diferentes.
    </p>`,
})
export class DashboardPage implements OnInit {
  api = inject(Api);
  loading = signal(true);
  error = signal("");
  data = signal<Dashboard | null>(null);
  ngOnInit() {
    void this.load();
  }
  async load() {
    this.loading.set(true);
    this.error.set("");
    try {
      this.data.set(await this.api.get<Dashboard>("/dashboard"));
    } catch (e) {
      this.error.set(errorText(e));
    } finally {
      this.loading.set(false);
    }
  }
}
