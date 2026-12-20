import { call } from "./client";

export function homeGreeting(): Promise<any> {
  return call("HomeService.Greeting");
}
export function homeDashboard(): Promise<any> {
  return call("HomeService.Dashboard");
}
export function searchGlobal(query: string, limit = 5): Promise<any> {
  return call("SearchService.Global", [query, limit]);
}
