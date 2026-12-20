import type { RouteDef } from "../../lib/routing/types";
import SearchScreen from "./screens/SearchScreen.svelte";

export const routes: RouteDef[] = [
  { name: "search", titleKey: "nav.titleSearch", component: SearchScreen },
];
