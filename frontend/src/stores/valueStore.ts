import { DescribeResult, RunInput, RunResult } from "@/types/protocol";
import { defineStore } from "pinia";

export const useValueStore = defineStore("input", {
  state: () => ({
    inputs: {} as RunInput,
    results: undefined as RunResult | undefined,
    description: undefined as DescribeResult | undefined,
  }),
  getters: {},
  actions: {
    setInput(id: string, val: any) {
      this.inputs[id] = val;
    },
    reset(id: string) {
      if (!!this.description) {
        const input = this.description.groups
          .map((gg) => gg.inputs)
          .flat(1)
          .find((ii) => ii.id === id);

        if (input?.default !== undefined) {
          this.inputs[id] = input.default;
        }
      }
    },
    resetAll() {
      if (!!this.description) {
        this.description.groups.forEach((gg) =>
          gg.inputs.forEach((ii) => {
            if (ii.default !== undefined) {
              this.inputs[ii.id] = ii.default;
            }
          }),
        );
      }
    },
  },
});
