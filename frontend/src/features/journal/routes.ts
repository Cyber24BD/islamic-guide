import { NotebookPen } from "lucide-svelte";
import type { RouteDef } from "../../lib/routing/types";
import JournalListScreen from "./screens/JournalListScreen.svelte";
import JournalEditorScreen from "./screens/JournalEditorScreen.svelte";

export const routes: RouteDef[] = [
  {
    name: "journal.list",
    titleKey: "nav.titleJournal",
    component: JournalListScreen,
    icon: NotebookPen,
    nav: { group: "worship", order: 5, sidebar: true, labelKey: "nav.journal" },
  },
  { name: "journal.editor", titleKey: "nav.titleJournal", component: JournalEditorScreen },
];
