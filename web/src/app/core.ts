import {
  Injectable,
  signal,
  inject,
  Component,
  Input,
  Output,
  EventEmitter,
  ElementRef,
  ViewChild,
  AfterViewInit,
  OnDestroy,
} from "@angular/core";
import { Router, CanActivateFn } from "@angular/router";

export interface User {
  id: number;
  name: string;
  username: string;
}
export interface Item {
  id: number;
  name: string;
  category: string;
  unit: string;
  balance: number;
}
export interface Movement {
  id: number;
  type: "entry" | "exit";
  item_id: number;
  item_name: string;
  category: string;
  quantity: number;
  unit: string;
  date: string;
  donor: string;
  notes: string;
  purpose: string;
  campaign_id: number | null;
  campaign_title: string;
  responsible_name: string;
  created_at: string;
}
export interface Volunteer {
  id: number;
  name: string;
  contact: string;
  availability: string;
  status: "active" | "inactive";
}
export interface Campaign {
  id: number;
  title: string;
  description: string;
  start_date: string;
  end_date: string;
  location: string;
  contact: string;
  needed_items: string;
  status: "draft" | "published" | "closed";
}
export interface Dashboard {
  active_volunteers: number;
  published_campaigns: number;
  items_in_stock: number;
  movements_count: number;
  recent_movements: Movement[];
}
export interface Page<T> {
  items: T[];
  total: number;
  page: number;
  page_size: number;
}
export class ApiError extends Error {
  constructor(
    message: string,
    public status: number,
  ) {
    super(message);
  }
}
export const errorText = (e: unknown): string =>
  e instanceof Error
    ? e.message
    : "Não foi possível concluir a solicitação. Tente novamente.";
export const query = (values: Record<string, string | number>): string => {
  const p = new URLSearchParams();
  for (const [k, v] of Object.entries(values))
    if (v !== "") p.set(k, String(v));
  return p.toString();
};
@Injectable({ providedIn: "root" })
export class Api {
  async get<T>(path: string): Promise<T> {
    return this.request<T>(path);
  }
  async send<T>(path: string, body: unknown = {}, method = "POST"): Promise<T> {
    return this.request<T>(path, {
      method,
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    });
  }
  private async request<T>(
    path: string,
    options: RequestInit = {},
  ): Promise<T> {
    let response: Response;
    try {
      response = await fetch("/api" + path, {
        ...options,
        credentials: "same-origin",
        headers: { Accept: "application/json", ...options.headers },
      });
    } catch {
      throw new ApiError(
        "Sem conexão com o servidor. Verifique a conexão e tente novamente.",
        0,
      );
    }
    let data: unknown;
    try {
      data = await response.json();
    } catch {
      throw new ApiError(
        "O servidor não retornou uma resposta válida. Tente novamente.",
        response.status,
      );
    }
    if (!response.ok)
      throw new ApiError(
        (data as { error?: string }).error ||
          "Não foi possível concluir a solicitação.",
        response.status,
      );
    return data as T;
  }
}
@Injectable({ providedIn: "root" })
export class Auth {
  api = inject(Api);
  user = signal<User | null>(null);
  private ready: Promise<void> | null = null;
  ensure(): Promise<void> {
    return (this.ready ??= this.api
      .get<{ user: User }>("/auth/me")
      .then((r) => {
        this.user.set(r.user);
      })
      .catch(() => {
        this.user.set(null);
      }));
  }
  async login(username: string, password: string): Promise<void> {
    const r = await this.api.send<{ user: User }>("/auth/login", {
      username,
      password,
    });
    this.user.set(r.user);
    this.ready = Promise.resolve();
  }
  async logout(): Promise<void> {
    await this.api.send("/auth/logout");
    this.user.set(null);
    this.ready = null;
  }
}
export const authGuard: CanActivateFn = async () => {
  const a = inject(Auth),
    router = inject(Router);
  await a.ensure();
  return a.user() ? true : router.createUrlTree(["/entrar"]);
};
@Injectable({ providedIn: "root" })
export class Notice {
  text = signal("");
  private timer: ReturnType<typeof setTimeout> | undefined;
  show(text: string) {
    clearTimeout(this.timer);
    this.text.set(text);
    this.timer = setTimeout(() => this.text.set(""), 6500);
  }
}
@Component({
  selector: "app-icon",
  standalone: true,
  template: `<svg
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    stroke-width="1.7"
    stroke-linecap="round"
    stroke-linejoin="round"
    aria-hidden="true"
  >
    <path [attr.d]="paths[name] || paths['circle']" />
  </svg>`,
})
export class Icon {
  @Input() name = "circle";
  paths: Record<string, string> = {
    dashboard: "M3 3h7v7H3z M14 3h7v7h-7z M3 14h7v7H3z M14 14h7v7h-7z",
    box: "m3 7 9-4 9 4v10l-9 4-9-4V7Zm0 0 9 4 9-4M12 11v10M7 5l10 5",
    arrows: "M4 7h15m-4-4 4 4-4 4M20 17H5m4-4-4 4 4 4",
    users:
      "M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2M16 4a4 4 0 0 1 0 8M22 21v-2a4 4 0 0 0-3-3.87M13 7a4 4 0 1 1-8 0 4 4 0 0 1 8 0",
    campaign: "m3 10 15-6v16L3 14v-4Zm4 6 1 5h4l-2-4M21 8v8",
    book: "M12 5v16M3 3c4 0 6 0 9 2 3-2 5-2 9-2v16c-4 0-6 0-9 2-3-2-5-2-9-2V3Z",
    arrow: "M5 12h14m-6-6 6 6-6 6",
    plus: "M12 5v14M5 12h14",
    check: "m5 12 4 4L19 6",
    close: "m6 6 12 12M6 18 18 6",
    search: "M21 21l-5-5M18 10a8 8 0 1 1-16 0 8 8 0 0 1 16 0",
    logout: "M9 21H4V3h5m5 4 5 5-5 5M9 12h12",
    menu: "M3 6h18M3 12h18M3 18h18",
    external: "M14 3h7v7M10 14 21 3M21 14v7H3V3h7",
    calendar: "M4 5h16v16H4zM8 3v4m8-4v4M4 10h16",
    pin: "M12 22S4 14 4 9a8 8 0 0 1 16 0c0 5-8 13-8 13Zm3-13a3 3 0 1 0-6 0 3 3 0 0 0 6 0",
    info: "M12 11v6m0-10v.01M22 12a10 10 0 1 1-20 0 10 10 0 0 1 20 0",
    heart: "M20 4c-3-2-6 0-8 2-2-2-5-4-8-2-6 5 1 11 8 17 7-6 14-12 8-17Z",
    edit: "m15 4 5 5M3 21l5-1L21 7l-5-5L3 15v6Z",
    circle: "M22 12a10 10 0 1 1-20 0 10 10 0 0 1 20 0",
  };
}
@Component({
  selector: "app-modal",
  standalone: true,
  imports: [Icon],
  template: `<dialog
    #dialog
    aria-modal="true"
    aria-labelledby="modal-title"
    (cancel)="cancel($event)"
    (keydown)="trap($event)"
  >
    <div class="modal-heading">
      <div>
        <span class="eyebrow">GESTÃO SOLIDÁRIA</span>
        <h2 id="modal-title">{{ title }}</h2>
      </div>
      <button
        type="button"
        class="icon-button"
        aria-label="Fechar janela"
        [disabled]="busy"
        (click)="closed.emit()"
      >
        <app-icon name="close" />
      </button>
    </div>
    <ng-content />
  </dialog>`,
})
export class Modal implements AfterViewInit, OnDestroy {
  @Input({ required: true }) title = "";
  @Input() busy = false;
  @Output() closed = new EventEmitter<void>();
  @ViewChild("dialog", { static: true }) ref!: ElementRef<HTMLDialogElement>;
  private origin = document.activeElement as HTMLElement | null;
  ngAfterViewInit() {
    this.ref.nativeElement.showModal();
    const input = this.ref.nativeElement.querySelector<HTMLElement>(
      "input,select,textarea,[data-autofocus]",
    );
    input?.focus();
  }
  ngOnDestroy() {
    this.ref.nativeElement.close();
    if (this.origin?.isConnected) {
      this.origin.focus();
      return;
    }
    const label = this.origin?.getAttribute("aria-label");
    const text = this.origin?.textContent?.trim();
    const equivalent = Array.from(
      document.querySelectorAll<HTMLElement>("button,a"),
    ).find(
      (e) =>
        (label && e.getAttribute("aria-label") === label) ||
        (!label && text && e.textContent?.trim() === text),
    );
    (
      equivalent ||
      document.querySelector<HTMLElement>(".page-heading .button") ||
      document.getElementById("conteudo")
    )?.focus({ preventScroll: true });
  }
  cancel(event: Event) {
    event.preventDefault();
    if (!this.busy) this.closed.emit();
  }
  trap(event: KeyboardEvent) {
    if (event.key !== "Tab") return;
    const nodes = Array.from(
      this.ref.nativeElement.querySelectorAll<HTMLElement>(
        'button:not([disabled]),a[href],input:not([disabled]),select:not([disabled]),textarea:not([disabled]),[tabindex="0"]',
      ),
    ).filter((n) => n.getClientRects().length);
    if (!nodes.length) {
      event.preventDefault();
      return;
    }
    const first = nodes[0],
      last = nodes[nodes.length - 1];
    if (event.shiftKey && document.activeElement === first) {
      last.focus();
      event.preventDefault();
    } else if (!event.shiftKey && document.activeElement === last) {
      first.focus();
      event.preventDefault();
    }
  }
}
