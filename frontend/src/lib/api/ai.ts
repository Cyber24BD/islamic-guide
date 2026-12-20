import { call } from "./client";

export function listAIProviders(): Promise<any[]> {
  return call<any[]>("AIService.ListProviders").then((r) => r ?? []);
}
export function getAIProvider(id: number): Promise<any> {
  return call("AIService.GetProvider", [id]);
}
export function createAIProvider(input: Record<string, unknown>): Promise<any> {
  return call("AIService.CreateProvider", [input]);
}
export function updateAIProvider(id: number, input: Record<string, unknown>): Promise<any> {
  return call("AIService.UpdateProvider", [id, input]);
}
export function deleteAIProvider(id: number): Promise<void> {
  return call<void>("AIService.DeleteProvider", [id]);
}
export function setAIProviderKey(id: number, key: string): Promise<any> {
  return call("AIService.SetProviderKey", [id, key]);
}
export function testAIProvider(id: number): Promise<any> {
  return call("AIService.TestProvider", [id]);
}
export function fetchAIModels(id: number): Promise<any[]> {
  return call<any[]>("AIService.FetchModels", [id]).then((r) => r ?? []);
}
export function listAIModels(id: number): Promise<any[]> {
  return call<any[]>("AIService.ListModels", [id]).then((r) => r ?? []);
}
export function setDefaultAIModel(id: number, model: string): Promise<any> {
  return call("AIService.SetDefaultModel", [id, model]);
}
export function listAISessions(limit = 30): Promise<any[]> {
  return call<any[]>("AIService.ListSessions", [limit]).then((r) => r ?? []);
}
export function getAISession(id: number): Promise<any> {
  return call("AIService.GetSession", [id]);
}
export function createAISession(input: Record<string, unknown>): Promise<any> {
  return call("AIService.CreateSession", [input]);
}
export function deleteAISession(id: number): Promise<void> {
  return call<void>("AIService.DeleteSession", [id]);
}
export function renameAISession(id: number, title: string): Promise<void> {
  return call<void>("AIService.RenameSession", [id, title]);
}
export function setAISessionOptions(id: number, providerId: number, model: string, autoApprove: boolean): Promise<any> {
  return call("AIService.SetSessionOptions", [id, providerId, model, autoApprove]);
}
export function setAISessionAutoApprove(id: number, auto: boolean): Promise<any> {
  return call("AIService.SetSessionAutoApprove", [id, auto]);
}
export function sendAIMessage(sessionId: number, text: string, screenContext = ""): Promise<void> {
  return call<void>("AIService.Send", [sessionId, text, screenContext]);
}
export function stopAIMessage(sessionId: number): Promise<void> {
  return call<void>("AIService.Stop", [sessionId]);
}
export function aiSessionActive(sessionId: number): Promise<boolean> {
  return call<boolean>("AIService.Active", [sessionId]);
}
export function pendingAIApprovals(sessionId: number): Promise<any[]> {
  return call<any[]>("AIService.PendingApprovals", [sessionId]).then((r) => r ?? []);
}
export function approveAI(requestId: string, approved: boolean): Promise<void> {
  return call<void>("AIService.Approve", [requestId, approved]);
}
export function listAIAudit(limit = 50, offset = 0): Promise<any[]> {
  return call<any[]>("AIService.ListAudit", [limit, offset]).then((r) => r ?? []);
}
export function getAIAudit(id: number): Promise<any> {
  return call("AIService.GetAudit", [id]);
}
export function undoAIAudit(id: number): Promise<void> {
  return call<void>("AIService.UndoAudit", [id]);
}
