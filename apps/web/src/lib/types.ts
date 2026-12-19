import type { components } from "@/lib/api-types";

type Schemas = components["schemas"];

export type User = Schemas["User"];
export type HouseholdRef = Schemas["HouseholdRef"];
export type Member = Schemas["Member"];
export type AuthResponse = Schemas["AuthResponse"];
export type MeResponse = Schemas["MeResponse"];
export type CreateHouseholdResponse = Schemas["CreateHouseholdResponse"];
export type CurrentHouseholdResponse = Schemas["CurrentHouseholdResponse"];
export type InviteResponse = Schemas["InviteResponse"];

export type Category = Schemas["Category"];
export type BankAccount = Schemas["BankAccount"];
export type CreditCard = Schemas["CreditCard"];
export type Purchase = Schemas["Purchase"];
export type Transaction = Schemas["Transaction"];
export type InstallmentItem = Schemas["InstallmentItem"];
export type Invoice = Schemas["Invoice"];
export type CardPaymentResponse = Schemas["CardPaymentResponse"];
export type FutureIncome = Schemas["FutureIncome"];
export type Debt = Schemas["Debt"];
export type DebtBalanceUpdate = Schemas["DebtBalanceUpdate"];
export type DebtDetailResponse = Schemas["DebtDetailResponse"];
export type Movement = Schemas["Movement"];
export type Dashboard = Schemas["Dashboard"];
export type TransferResponse = Schemas["TransferResponse"];

export type HealthScore = Schemas["HealthScoreResponse"];
export type Cashflow = Schemas["CashflowResponse"];
export type Alert = Schemas["Alert"];
export type AlertsResponse = Schemas["AlertsResponse"];
export type SimulateResponse = Schemas["SimulateResponse"];
export type SimStrategyResult = Schemas["SimStrategyResult"];

export type ChatThread = Schemas["ChatThread"];
export type ChatMessage = Schemas["ChatMessage"];
export type ChatThreadsResponse = Schemas["ChatThreadsResponse"];
export type ChatThreadDetail = Schemas["ChatThreadDetail"];
export type LLMUsageSummary = Schemas["LLMUsageSummary"];
export type LLMUsageToday = Schemas["LLMUsageToday"];
export type HouseholdExportResponse = Schemas["HouseholdExportResponse"];
export type SpendingCategoryItem = Schemas["SpendingCategoryItem"];
export type SpendingByCategoryResponse = Schemas["SpendingByCategoryResponse"];

export type OFXPreviewResponse = Schemas["OFXPreviewResponse"];
export type OFXEntryPreview = Schemas["OFXEntryPreview"];
export type OFXUnmatchedExisting = Schemas["OFXUnmatchedExisting"];
export type OFXImportRequest = Schemas["OFXImportRequest"];
export type OFXImportResponse = Schemas["OFXImportResponse"];
