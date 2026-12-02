import { Component, inject, signal, OnInit } from "@angular/core";
import { CommonModule } from "@angular/common";
import { FormsModule, NgForm } from "@angular/forms";
import { Router, RouterLink } from "@angular/router";
import { Api, Auth, Campaign, Icon, errorText } from "./core";
@Component({
  selector: "app-public",
  standalone: true,
  imports: [CommonModule, RouterLink, Icon],
  template: `
    <section class="public-hero">
      <div class="hero-text">
        <span class="eyebrow"
          ><span class="small-line"></span> SOLIDARIEDADE SE CONSTRÓI EM
          CONJUNTO</span
        >
        <h1>Pequenos gestos.<br /><em>Novas possibilidades.</em></h1>
        <p>
          Conheça as campanhas e descubra como contribuir. Um lugar para
          aproximar quem quer ajudar de iniciativas de acolhimento.
        </p>
        <a class="button primary" href="#campanhas"
          >Conhecer as campanhas<app-icon name="arrow" /></a
        ><span class="hero-disclaimer"
          >Confirme os detalhes de eventos futuros pelo contato
          cadastrado.</span
        >
      </div>
      <div class="hero-art" aria-hidden="true">
        <div class="art-orbit orbit-one"></div>
        <div class="art-orbit orbit-two"></div>
        <div class="art-tile tile-one">
          <app-icon name="heart" /><span>Cuidado que conecta</span>
        </div>
        <div class="art-tile tile-two">
          <app-icon name="users" /><span>Juntos, fazemos parte.</span>
        </div>
        <div class="arch">
          <svg viewBox="0 0 200 240">
            <path
              d="M40 240V103a60 60 0 0 1 120 0v137M65 240V105a35 35 0 0 1 70 0v135M100 240V105"
              fill="none"
              stroke="currentColor"
              stroke-width="2"
            />
            <path
              d="M15 240V100a85 85 0 0 1 170 0v140"
              fill="none"
              stroke="currentColor"
              stroke-width="2"
            />
          </svg>
        </div>
        <span class="art-caption">CÍRCULOS DE SOLIDARIEDADE</span>
      </div>
    </section>
    <section class="public-section" id="campanhas">
      <div class="section-heading">
        <div>
          <span class="eyebrow">PARTICIPE DO QUE IMPORTA</span>
          <h2>Campanhas em destaque</h2>
          <p class="muted">
            Consulte as campanhas publicadas e confirme os detalhes pelo contato
            cadastrado.
          </p>
        </div>
        <a class="text-link" routerLink="/guia"
          >Como participar<app-icon name="arrow"
        /></a>
      </div>
      @if (loading()) {
        <div class="loading" role="status">Carregando campanhas…</div>
      } @else if (error()) {
        <div class="error-box" role="alert">
          {{ error()
          }}<button class="button secondary" (click)="load()">
            Tentar novamente
          </button>
        </div>
      } @else if (!campaigns().length) {
        <div class="empty">
          <app-icon name="campaign" />
          <h3>Nenhuma campanha publicada</h3>
          <p>
            Quando uma iniciativa for publicada, os detalhes aparecerão aqui.
          </p>
        </div>
      } @else {
        <div class="campaign-grid">
          @for (c of campaigns(); track c.id) {
            <article class="campaign-card">
              <div class="campaign-cover">
                <app-icon name="heart" /><span class="badge"
                  >Campanha publicada</span
                ><span class="cover-lines" aria-hidden="true"></span>
              </div>
              <div class="campaign-content">
                <span class="eyebrow">INICIATIVA SOLIDÁRIA</span>
                <h3>{{ c.title }}</h3>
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
                <div class="needed">
                  <strong>O que contribuir</strong>
                  <p>{{ c.needed_items }}</p>
                </div>
                <div class="participate">
                  <strong>Como participar</strong>
                  <p>{{ c.contact || "Consulte o local indicado acima." }}</p>
                  <span class="small muted"
                    >Confirme datas, local e itens de eventos futuros pelo
                    contato cadastrado antes de participar.</span
                  >
                </div>
              </div>
            </article>
          }
        </div>
      }
    </section>
    <section class="care-strip">
      <span class="care-icon"><app-icon name="book" /></span>
      <div>
        <h2>Ajudar começa com informação.</h2>
        <p>Entenda como funciona a participação e o cuidado com os dados.</p>
      </div>
      <a class="button secondary" routerLink="/guia"
        >Ver orientações<app-icon name="arrow"
      /></a>
    </section>
  `,
})
export class PublicPage implements OnInit {
  api = inject(Api);
  campaigns = signal<Campaign[]>([]);
  loading = signal(true);
  error = signal("");
  ngOnInit() {
    void this.load();
  }
  async load() {
    this.loading.set(true);
    this.error.set("");
    try {
      const r = await this.api.get<{ items: Campaign[] }>("/public/campaigns");
      this.campaigns.set(r.items || []);
    } catch (e) {
      this.error.set(errorText(e));
    } finally {
      this.loading.set(false);
    }
  }
}
@Component({
  selector: "app-login",
  standalone: true,
  imports: [FormsModule, RouterLink, Icon],
  template: `<section class="login-layout">
    <div class="login-intro">
      <span class="eyebrow">ÁREA DE GESTÃO</span>
      <h1>Mais organização.<br /><em>Mais cuidado.</em></h1>
      <p>
        Um espaço para acompanhar doações, organizar voluntários e manter as
        campanhas em movimento.
      </p>
      <div class="login-note">
        <app-icon name="info" />
        <p>
          Acesso interno restrito a pessoas autorizadas. Entre com seu usuário e
          senha e mantenha os dados cadastrais protegidos.
        </p>
      </div>
      <a class="text-link" routerLink="/campanhas"
        ><app-icon name="arrow" />Voltar às campanhas públicas</a
      >
    </div>
    <div class="login-card">
      <span class="eyebrow">BEM-VINDO AO CÍRCULO</span>
      <h2>Acesso responsável</h2>
      <p class="muted">A gestão é restrita a pessoas autorizadas.</p>
      @if (error()) {
        <div class="error-box" role="alert">{{ error() }}</div>
      }
      <form #form="ngForm" (ngSubmit)="login(form)" novalidate>
        <div class="field">
          <label for="username">Usuário <span aria-hidden="true">*</span></label
          ><input
            id="username"
            name="username"
            [(ngModel)]="username"
            required
            maxlength="100"
            autocomplete="username"
            [attr.aria-invalid]="form.submitted && !username ? 'true' : null"
          />
          @if (form.submitted && !username) {
            <span class="field-error">Informe o usuário.</span>
          }
        </div>
        <div class="field">
          <label for="password">Senha <span aria-hidden="true">*</span></label
          ><input
            id="password"
            name="password"
            [(ngModel)]="password"
            type="password"
            required
            maxlength="200"
            autocomplete="current-password"
            [attr.aria-invalid]="form.submitted && !password ? 'true' : null"
          />
          @if (form.submitted && !password) {
            <span class="field-error">Informe a senha.</span>
          }
        </div>
        <button type="submit" class="button secondary full" [disabled]="busy()">
          {{ busy() ? "Acessando…" : "Entrar com minha conta" }}
        </button>
        <p class="small muted">
          Campos com * são obrigatórios. Não há cadastro público de contas.
        </p>
      </form>
    </div>
  </section>`,
})
export class LoginPage {
  auth = inject(Auth);
  router = inject(Router);
  busy = signal(false);
  error = signal("");
  username = "";
  password = "";
  async login(form: NgForm) {
    if (form.invalid) {
      this.error.set("Confira os campos obrigatórios.");
      document
        .querySelector<HTMLElement>("#username:invalid,#password:invalid")
        ?.focus();
      return;
    }
    this.busy.set(true);
    this.error.set("");
    try {
      await this.auth.login(this.username, this.password);
      this.password = "";
      await this.router.navigate(["/admin"]);
    } catch (e) {
      this.error.set(errorText(e));
    } finally {
      this.busy.set(false);
    }
  }
}
@Component({
  selector: "app-guide",
  standalone: true,
  imports: [RouterLink, Icon],
  template: `<div class="page-heading">
      <div>
        <span class="eyebrow">ORIENTAÇÕES E CUIDADO</span>
        <h1>{{ internal ? "Guia de uso" : "Como participar" }}</h1>
        <p class="muted">Um caminho simples para entender cada etapa.</p>
      </div>
    </div>
    <section class="guide-callout">
      <app-icon name="info" />
      <div>
        <h2>Antes de começar</h2>
        <p>
          Use este espaço para consultar campanhas e organizar a gestão
          solidária. O acesso interno é restrito a pessoas autorizadas. Confirme
          os detalhes de eventos futuros pelo contato cadastrado.
        </p>
      </div>
    </section>
    <section class="guide-callout">
      <app-icon name="book" />
      <div>
        <h2>Manual de uso</h2>
        <p>
          Consulte o passo a passo e as perguntas frequentes. A leitura do
          manual é livre; a área de gestão continua restrita a pessoas
          autorizadas.
        </p>
        <a
          class="button secondary"
          href="/manual-circulo-italiano.pdf"
          target="_blank"
          rel="noopener"
        >
          Abrir manual em PDF <app-icon name="external" />
        </a>
      </div>
    </section>
    <div class="guide-grid">
      <section class="panel guide-card">
        <span class="step-number">01</span>
        <h2>Conheça as campanhas</h2>
        <p>
          A página pública mostra apenas campanhas publicadas. Consulte o
          período, os itens necessários e o local ou contato indicado em cada
          cartão.
        </p>
        <p>
          Antes de participar de eventos futuros, confirme datas, local e itens
          necessários pelo contato cadastrado.
        </p>
        <a class="text-link" routerLink="/campanhas"
          >Ver campanhas<app-icon name="arrow"
        /></a>
      </section>
      <section class="panel guide-card">
        <span class="step-number">02</span>
        <h2>Participe com cuidado</h2>
        <p>
          Combine a entrega pelo contato cadastrado e confirme quais itens são
          aceitos. Doações podem ser anônimas; não é necessário identificar
          beneficiários.
        </p>
        <p>
          A ferramenta não possui pagamentos, inscrição pública de voluntários
          ou integração com redes sociais.
        </p>
      </section>
      @if (internal) {
        <section class="panel guide-card">
          <span class="step-number">03</span>
          <h2>Registre entradas e destinações</h2>
          <p>
            Em <strong>Doações e destinações</strong>, escolha o tipo de
            movimentação, o item, uma quantidade positiva e uma data válida. A
            unidade e a categoria são vinculadas ao item.
          </p>
          <p>
            Na entrada, o doador é opcional. Na saída, indique uma finalidade ou
            campanha. O saldo não pode ficar negativo; o responsável vem da
            sessão. Registros não são editados nem apagados.
          </p>
          <a class="text-link" routerLink="/admin/movimentacoes"
            >Registrar movimentação<app-icon name="arrow"
          /></a>
        </section>
        <section class="panel guide-card">
          <span class="step-number">04</span>
          <h2>Confira o estoque</h2>
          <p>
            Em <strong>Estoque e histórico</strong>, consulte o saldo atual de
            cada item e unidade. Não há soma entre quilogramas, litros e
            unidades.
          </p>
          <p>
            Use filtros de período, categoria, item e tipo no histórico, com
            paginação. Esses filtros não alteram o saldo total atual.
          </p>
          <a class="text-link" routerLink="/admin/estoque"
            >Consultar estoque<app-icon name="arrow"
          /></a>
        </section>
        <section class="panel guide-card">
          <span class="step-number">05</span>
          <h2>Organize os voluntários</h2>
          <p>
            Cadastre somente nome, contato e disponibilidade. Pesquise, edite ou
            altere a situação do cadastro. A inativação pede confirmação; a
            reativação mantém o mesmo registro.
          </p>
          <p>
            O cadastro de voluntário não cria uma conta de acesso. Não registre
            CPF, endereço, dados de saúde ou outros dados sensíveis.
          </p>
          <a class="text-link" routerLink="/admin/voluntarios"
            >Gerenciar voluntários<app-icon name="arrow"
          /></a>
        </section>
        <section class="panel guide-card">
          <span class="step-number">06</span>
          <h2>Prepare e publique campanhas</h2>
          <p>
            Crie um rascunho com título, descrição, período, local ou contato e
            itens necessários. Revise antes de publicar.
          </p>
          <p>
            Apenas campanhas publicadas aparecem no público. Ao encerrar,
            confirme a ação: a campanha deixa a página pública, mas permanece na
            gestão. Use <strong>Sair</strong> para revogar sua sessão ao
            concluir.
          </p>
          <a class="text-link" routerLink="/admin/campanhas"
            >Gerenciar campanhas<app-icon name="arrow"
          /></a>
        </section>
      }
    </div>`,
})
export class GuidePage {
  internal = inject(Router).url.startsWith("/admin");
}
@Component({
  selector: "app-not-found",
  standalone: true,
  imports: [RouterLink],
  template: `<section class="empty">
    <span class="eyebrow">PÁGINA NÃO ENCONTRADA</span>
    <h1>Este caminho não existe.</h1>
    <p>Volte para as campanhas e continue por lá.</p>
    <a class="button primary" routerLink="/campanhas">Ir para campanhas</a>
  </section>`,
})
export class NotFoundPage {}
