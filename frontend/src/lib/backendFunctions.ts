import { useValueStore } from "@/stores/valueStore";
import { DescribeResult, RunResult } from "@/types/protocol";
import {
  Execute,
  ExportAsPDF,
  OpenFile,
  OpenInput,
  Reload,
  SaveInput,
  SaveInputAs,
} from "bindings/github.com/z1glr/script_gui/backend";
import { showBlockingSpinner } from "@/components/ui/BlockingSpinner.vue";
import { useProgramStore } from "@/stores/program";
import { toast } from "vue-sonner";

export async function openFile() {
  const resolve = showBlockingSpinner({
    Title: "Open Script",
    Description: "Choose script for calculations.",
  });

  try {
    const res = await OpenFile();

    // no result -> don't proceed (propably dialog closed)
    if (res == "") {
      resolve();
      return;
    }

    const values = useValueStore();
    const program = useProgramStore();

    values.description = JSON.parse(res) as DescribeResult;
    values.resetAll();

    toast.success("Script opened");

    program.setViewInputs();
  } catch (e) {
    toast.error("Sript open failed");
  } finally {
    resolve();
  }
}

export async function calculate() {
  const resolve = showBlockingSpinner({
    Title: "Calculating",
    Description: "The results are getting calculated.",
  });

  const values = useValueStore();

  try {
    const res = await Execute(JSON.stringify(values.inputs));

    const program = useProgramStore();
    values.results = JSON.parse(res) as RunResult;

    toast.success("Results calculated");
    program.setViewResults();
  } catch (e) {
    toast.warning("Calculation failed");
  } finally {
    resolve();
  }
}

export async function reload() {
  const resolve = showBlockingSpinner({
    Title: "Reloading Script",
    Description: "Opened script is getting reloaded from disk.",
  });

  try {
    const res = await Reload();

    const values = useValueStore();
    const program = useProgramStore();

    values.$reset();
    values.description = JSON.parse(res) as DescribeResult;
    values.resetAll();

    toast.success("Script reloaded");
    program.setViewInputs();
  } catch {
    toast.error("Script reload failed");
  } finally {
    resolve();
  }
}

export async function saveInput() {
  const values = useValueStore();

  try {
    await SaveInput(JSON.stringify(values.inputs));
    toast.success("Input saved");
  } catch {
    toast.error("Saving input failed");
  }
}

export async function saveInputAs() {
  const values = useValueStore();

  try {
    await SaveInputAs(JSON.stringify(values.inputs));
    toast.success("Input saved");
  } catch {
    toast.error("Saving input failed");
  }
}

export async function openInput() {
  try {
    const res = await OpenInput();

    const values = useValueStore();
    values.inputs = JSON.parse(res);

    toast.success("Input loaded");
  } catch {
    toast.error("Loading input failed");
  }
}

export async function exportResults() {
  // if there are no results, calculate first
  const values = useValueStore();

  if (values.results == null) {
    await calculate();
  }

  const resolve = showBlockingSpinner({
    Title: "Exporting",
    Description: "The results are getting calculated and exported.",
  });

  try {
    await ExportAsPDF();
    toast.success("Results exported");
  } catch {
    toast.error("Exporting results failed");
  } finally {
    resolve();
  }
}
