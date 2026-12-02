export type DashboardCardAccent = "primary" | "info" | "warning" | "success";

export interface DashboardRunItem {
  id: number;
  primary: string;
  secondary?: string;
  status: string;
  createdAt: string;
}

export { default as DashboardRunSummaryCard } from "./dashboard-run-summary-card.vue";
