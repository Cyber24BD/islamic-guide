import { call } from "./client";

export function mcpStatus(): Promise<any> {
  return call("MCPService.Status");
}
export function mcpStartServer(): Promise<any> {
  return call("MCPService.StartServer");
}
export function mcpStopServer(): Promise<any> {
  return call("MCPService.StopServer");
}
export function mcpRestartServer(): Promise<any> {
  return call("MCPService.RestartServer");
}
export function mcpSetPort(port: number): Promise<any> {
  return call("MCPService.SetPort", [port]);
}
export function mcpSetReadOnly(enabled: boolean): Promise<any> {
  return call("MCPService.SetReadOnly", [enabled]);
}
export function mcpRevealToken(): Promise<string> {
  return call<string>("MCPService.RevealToken");
}
export function mcpRotateToken(): Promise<string> {
  return call<string>("MCPService.RotateToken");
}
export function mcpListServers(): Promise<any[]> {
  return call<any[]>("MCPService.ListServers").then((r) => r ?? []);
}
export function mcpGetServer(id: number): Promise<any> {
  return call("MCPService.GetServer", [id]);
}
export function mcpCreateServer(input: Record<string, unknown>): Promise<any> {
  return call("MCPService.CreateServer", [input]);
}
export function mcpUpdateServer(id: number, input: Record<string, unknown>): Promise<any> {
  return call("MCPService.UpdateServer", [id, input]);
}
export function mcpDeleteServer(id: number): Promise<void> {
  return call<void>("MCPService.DeleteServer", [id]);
}
export function mcpSyncServer(id: number): Promise<any> {
  return call("MCPService.SyncServer", [id]);
}
export function mcpListServerTools(id: number): Promise<any[]> {
  return call<any[]>("MCPService.ListServerTools", [id]).then((r) => r ?? []);
}
export function mcpSetToolEnabled(serverId: number, toolName: string, enabled: boolean): Promise<void> {
  return call<void>("MCPService.SetToolEnabled", [serverId, toolName, enabled]);
}
export function mcpListCallLog(limit = 50): Promise<any[]> {
  return call<any[]>("MCPService.ListCallLog", [limit]).then((r) => r ?? []);
}
