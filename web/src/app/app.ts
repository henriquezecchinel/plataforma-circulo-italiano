import { Component, inject, signal, OnInit } from "@angular/core";
import {
  RouterOutlet,
  RouterLink,
  RouterLinkActive,
  Router,
  NavigationEnd,
  Routes,
} from "@angular/router";
import { Api, Auth, Notice, Icon, authGuard, errorText } from "./core";
import { PublicPage, LoginPage, GuidePage, NotFoundPage } from "./public";
import { DashboardPage } from "./dashboard";
import { StockPage, MovementsPage } from "./stock";
import { VolunteersPage } from "./volunteers";
import { CampaignsPage } from "./campaigns";
export const routes: Routes = [
  {
    path: "",
    pathMatch: "full",
    component: PublicPage,
    title: "Campanhas · Círculo Italiano",
  },
  {
    path: "campanhas",
    component: PublicPage,
    title: "Campanhas · Círculo Italiano",
  },
  {
    path: "entrar",
    component: LoginPage,
    title: "Acesso responsável · Círculo Italiano",
  },
  {
    path: "guia",
    component: GuidePage,
    title: "Guia de participação · Círculo Italiano",
  },
  {
    path: "admin",
    canActivate: [authGuard],
    children: [
      {
        path: "",
        pathMatch: "full",
        component: DashboardPage,
        title: "Visão geral · Círculo Italiano",
      },
      {
        path: "movimentacoes",
        component: MovementsPage,
        title: "Doações e destinações · Círculo Italiano",
      },
      {
        path: "estoque",
        component: StockPage,
        title: "Estoque e histórico · Círculo Italiano",
      },
      {
        path: "voluntarios",
        component: VolunteersPage,
        title: "Voluntários · Círculo Italiano",
      },
      {
        path: "campanhas",
        component: CampaignsPage,
        title: "Gestão de campanhas · Círculo Italiano",
      },
      {
        path: "guia",
        component: GuidePage,
        title: "Guia de uso · Círculo Italiano",
      },
    ],
  },
  {
    path: "**",
    component: NotFoundPage,
    title: "Página não encontrada · Círculo Italiano",
  },
];
@Component({
  selector: "app-root",
  standalone: true,
  imports: [RouterOutlet, RouterLink, RouterLinkActive, Icon],
  template: `
    <a class="skip-link" href="#conteudo">Pular para o conteúdo</a>
    @if (isAdmin()) {
      <div class="admin-layout">
        <aside class="sidebar">
          <a class="brand" routerLink="/"
            ><span class="brand-mark">ci<span></span></span
            ><span>Círculo Italiano<small>GESTÃO SOLIDÁRIA</small></span></a
          ><span class="nav-label">ESPAÇO DE GESTÃO</span>
          <nav
            aria-label="Navegação administrativa"
            [class.mobile-open]="menu()"
          >
            @for (link of links; track link.url) {
              <a
                [routerLink]="link.url"
                routerLinkActive="active"
                [routerLinkActiveOptions]="{ exact: true }"
                ariaCurrentWhenActive="page"
                ><app-icon [name]="link.icon" />{{ link.label }}</a
              >
            }
            <div class="sidebar-divider"></div>
            <a routerLink="/campanhas"
              ><app-icon name="external" />Ver página pública</a
            >
          </nav>
          <div class="sidebar-bottom">
            <span class="small">Organizar para acolher.</span>
            <p>Um espaço de cuidado,<br />participação e solidariedade.</p>
            <span class="badge neutral">Acesso restrito</span>
          </div>
        </aside>
        <div class="admin-body">
          <header class="admin-header">
            <button
              class="icon-button mobile-menu"
              aria-label="Alternar navegação"
              [attr.aria-expanded]="menu()"
              (click)="menu.set(!menu())"
            >
              <app-icon name="menu" /></button
            ><span class="header-context"
              >Círculo Italiano <span>/ Gestão</span></span
            >
            <div class="account">
              <span class="avatar" aria-hidden="true">{{ initials() }}</span>
              <div class="account-name">
                {{ auth.user()?.name }}<small>Responsável</small>
              </div>
              <button
                class="button ghost compact"
                (click)="logout()"
                [disabled]="loggingOut()"
              >
                <app-icon name="logout" />Sair
              </button>
            </div>
          </header>
          <main id="conteudo" tabindex="-1" class="admin-content">
            <router-outlet />
          </main>
          <footer class="admin-footer">
            <span>Gestão solidária</span>
            <span>Acesso restrito · Cocal do Sul · SC</span>
          </footer>
        </div>
      </div>
    } @else {
      <header class="public-header">
        <a class="brand" routerLink="/"
          ><span class="brand-mark">ci<span></span></span
          ><span>Círculo Italiano<small>CONEXÕES QUE ACOLHEM</small></span></a
        >
        <nav aria-label="Navegação pública">
          <a
            routerLink="/campanhas"
            routerLinkActive="selected"
            ariaCurrentWhenActive="page"
            >Campanhas</a
          ><a
            routerLink="/guia"
            routerLinkActive="selected"
            ariaCurrentWhenActive="page"
            >Como participar</a
          >
          @if (auth.user()) {
            <a class="button secondary compact" routerLink="/admin"
              >Área de gestão<app-icon name="arrow"
            /></a>
          } @else {
            <a class="button secondary compact" routerLink="/entrar"
              >Acesso responsável<app-icon name="arrow"
            /></a>
          }
        </nav>
      </header>
      <main id="conteudo" class="public-main" tabindex="-1">
        <router-outlet />
      </main>
      <footer class="public-footer">
        <div>
          <strong>Círculo Italiano</strong>
          <p>Gestão solidária.<br />Cocal do Sul · SC.</p>
        </div>
        <div>
          <strong>Transparência em primeiro lugar</strong>
          <p>
            Acesso interno restrito a pessoas autorizadas.<br />Confirme eventos
            futuros pelo contato cadastrado.
          </p>
        </div>
        <a routerLink="/guia"
          >Orientações de participação <span aria-hidden="true">↗</span></a
        >
      </footer>
    }
    @if (connectionError()) {
      <div class="connection-notice" role="alert">
        {{ connectionError() }}
        <button class="text-button" (click)="checkConnection()">
          Tentar novamente
        </button>
      </div>
    }
    @if (notice.text()) {
      <div class="toast" role="status">
        <app-icon name="check" />{{ notice.text()
        }}<button
          class="icon-button"
          aria-label="Dispensar mensagem"
          (click)="notice.text.set('')"
        >
          <app-icon name="close" />
        </button>
      </div>
    }
    @if (logoutError()) {
      <div class="connection-notice" role="alert">{{ logoutError() }}</div>
    }
  `,
})
export class App implements OnInit {
  api = inject(Api);
  auth = inject(Auth);
  router = inject(Router);
  notice = inject(Notice);
  connectionError = signal("");
  menu = signal(false);
  isAdmin = signal(false);
  loggingOut = signal(false);
  logoutError = signal("");
  links = [
    { url: "/admin", icon: "dashboard", label: "Visão geral" },
    {
      url: "/admin/movimentacoes",
      icon: "arrows",
      label: "Doações e destinações",
    },
    { url: "/admin/estoque", icon: "box", label: "Estoque e histórico" },
    { url: "/admin/voluntarios", icon: "users", label: "Voluntários" },
    { url: "/admin/campanhas", icon: "campaign", label: "Campanhas" },
    { url: "/admin/guia", icon: "book", label: "Guia de uso" },
  ];
  constructor() {
    this.router.events.subscribe((e) => {
      if (e instanceof NavigationEnd) {
        this.isAdmin.set(e.urlAfterRedirects.startsWith("/admin"));
        this.menu.set(false);
        requestAnimationFrame(() => {
          const content = document.getElementById("conteudo");
          if (content && !content.contains(document.activeElement)) {
            content.focus({ preventScroll: true });
          }
        });
      }
    });
  }
  ngOnInit() {
    void this.checkConnection();
    void this.auth.ensure();
  }
  async checkConnection() {
    this.connectionError.set("");
    try {
      await this.api.get("/health");
    } catch (e) {
      this.connectionError.set(errorText(e));
    }
  }
  initials() {
    return (
      this.auth
        .user()
        ?.name.split(" ")
        .slice(0, 2)
        .map((n) => n[0])
        .join("")
        .toUpperCase() || "CI"
    );
  }
  async logout() {
    this.loggingOut.set(true);
    this.logoutError.set("");
    try {
      await this.auth.logout();
      await this.router.navigate(["/"]);
      this.notice.show("Sessão encerrada com segurança.");
    } catch (e) {
      this.logoutError.set(errorText(e));
    } finally {
      this.loggingOut.set(false);
    }
  }
}
