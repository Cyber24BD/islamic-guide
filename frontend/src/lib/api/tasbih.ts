import { call } from "./client";

export function listTasbihPresets(): Promise<any[]> {
  return call<any[]>("TasbihService.ListPresets").then((r) => r ?? []);
}
export function createTasbihPreset(nameBn: string, target: number): Promise<any> {
  return call("TasbihService.CreatePreset", [nameBn, target]);
}
export function deleteTasbihPreset(id: number): Promise<void> {
  return call<void>("TasbihService.DeletePreset", [id]);
}
export function activeTasbihSession(): Promise<any | null> {
  return call("TasbihService.ActiveSession");
}
export function startTasbihSession(presetId: number, target: number): Promise<any> {
  return call("TasbihService.StartSession", [presetId, target]);
}
export function countTasbih(sessionId: number): Promise<any> {
  return call("TasbihService.Count", [sessionId]);
}
export function resetTasbihSession(sessionId: number): Promise<any> {
  return call("TasbihService.ResetSession", [sessionId]);
}
export function endTasbihSession(sessionId: number): Promise<any> {
  return call("TasbihService.EndSession", [sessionId]);
}
export function tasbihHistory(limit = 20): Promise<any[]> {
  return call<any[]>("TasbihService.History", [limit]).then((r) => r ?? []);
}
export function tasbihSummary(): Promise<any> {
  return call("TasbihService.Summary");
}
