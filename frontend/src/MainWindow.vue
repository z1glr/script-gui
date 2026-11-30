<script setup lang="ts">
import Inputs from "@/components/inputs/Inputs.vue";
import Results from "@/components/result/Results.vue";
import { Accordion } from "@/components/ui/accordion";
import { useProgramStore } from "@/stores/program";

const program = useProgramStore();
</script>

<template>
  <div class="overflow-y-scroll flex-1 flex gap-2 flex-col overflow-x-clip">
    <Accordion type="multiple" v-model="program.visibleViewFields">
      <Inputs />

      <Results />
    </Accordion>
  </div>
</template>
