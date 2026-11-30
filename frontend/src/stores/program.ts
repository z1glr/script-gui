import { WelcomeData } from "bindings/github.com/z1glr/script_gui";
import { defineStore } from "pinia";

export const useProgramStore = defineStore("program", {
  state: () => ({
    welcome: {} as WelcomeData,
    visibleViewFields: [] as string[],
  }),
  getters: {},
  actions: {
    toggleViewField(...name: string[]) {
      const currentSet = new Set(this.visibleViewFields);

      return (this.visibleViewFields = Array.from(
        currentSet.symmetricDifference(new Set(name)),
      ));
    },

    setViewInputs() {
      this.visibleViewFields = ["inputs"];
    },
    setViewResults() {
      this.visibleViewFields = ["results"];
    },
  },
});
