import { bootstrapApplication } from "@angular/platform-browser";
import { provideRouter, withInMemoryScrolling } from "@angular/router";
import { LOCALE_ID } from "@angular/core";
import { registerLocaleData } from "@angular/common";
import pt from "@angular/common/locales/pt";
import { App, routes } from "./app/app";
registerLocaleData(pt);
bootstrapApplication(App, {
  providers: [
    provideRouter(
      routes,
      withInMemoryScrolling({ scrollPositionRestoration: "top" }),
    ),
    { provide: LOCALE_ID, useValue: "pt-BR" },
  ],
}).catch(console.error);
