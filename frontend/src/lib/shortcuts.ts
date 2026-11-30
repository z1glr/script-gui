import {
  calculate,
  openFile,
  openInput,
  reload,
  saveInput,
  saveInputAs,
} from "@/lib/backendFunctions";
import { useProgramStore } from "@/stores/program";
import { useValueStore } from "@/stores/valueStore";
import {
  ExportAsPDF,
  QuitProgram,
} from "bindings/github.com/z1glr/script_gui/backend";
import { useHotkey } from "vuetify";

export function hotkeys() {
  useHotkey("f5", () => {
    void calculate();
  });

  useHotkey("ctrl+r", () => {
    const program = useProgramStore();

    if (!program.welcome.StaticProgram) {
      void reload();
    }
  });

  useHotkey("ctrl+s", saveInput);

  useHotkey("ctrl+shift+s", saveInputAs);

  useHotkey("ctrl+o", openInput);

  useHotkey("ctrl+q", QuitProgram);

  useHotkey("ctrl+shift+o", () => {
    const program = useProgramStore();

    if (!program.welcome.StaticProgram) {
      void openFile();
    }
  });

  useHotkey("ctrl+e", ExportAsPDF);
}
