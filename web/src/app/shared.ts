import { Component, Input } from "@angular/core";
import { CommonModule } from "@angular/common";
import { Movement } from "./core";
@Component({
  selector: "app-movement-table",
  standalone: true,
  imports: [CommonModule],
  template: `<div
    class="table-scroll"
    tabindex="0"
    role="region"
    aria-label="Tabela de movimentações"
  >
    <table>
      <caption class="sr-only">
        Histórico de entradas e destinações registradas
      </caption>
      <thead>
        <tr>
          <th scope="col">Data</th>
          <th scope="col">Movimentação / item</th>
          <th scope="col" class="numeric">Quantidade</th>
          <th scope="col">Origem / destinação</th>
          <th scope="col">Responsável</th>
        </tr>
      </thead>
      <tbody>
        @for (m of items; track m.id) {
          <tr>
            <td class="nowrap">{{ m.date | date: "dd/MM/yyyy" : "UTC" }}</td>
            <td>
              <span class="badge" [class.soft-blue]="m.type === 'exit'">{{
                m.type === "entry" ? "Entrada" : "Saída"
              }}</span
              ><strong class="cell-title">{{ m.item_name }}</strong
              ><span class="muted small">{{ m.category }}</span>
            </td>
            <td class="numeric nowrap">
              <strong
                >{{ m.type === "entry" ? "+" : "−" }}
                {{ m.quantity | number: "1.0-3" }}</strong
              ><span class="muted"> {{ m.unit }}</span>
            </td>
            <td>
              {{
                m.type === "entry"
                  ? m.donor || (m.notes.startsWith("Saldo inicial informado pelo responsável") ? "Saldo inicial informado" : "Doação anônima")
                  : m.campaign_title || m.purpose
              }}
              @if (m.notes) {
                <span class="cell-note">{{ m.notes }}</span>
              }
            </td>
            <td>{{ m.responsible_name }}</td>
          </tr>
        }
      </tbody>
    </table>
  </div>`,
})
export class MovementTable {
  @Input() items: Movement[] = [];
}
