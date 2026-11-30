<script setup lang="ts">
import { BoolInput } from "@/types/protocol";
import { LucideRotateCcw } from "@lucide/vue";
import { useValueStore } from "@/stores/valueStore";
import { Checkbox } from "@/components/ui/checkbox";
import { Button } from "@/components/ui/button";

const { argument } = defineProps<{ argument: BoolInput }>();

const inputStore = useValueStore();
</script>

<template>
  <div class="flex items-center mr-2">
    <Checkbox
      class="mx-auto"
      v-model="inputStore.inputs[argument.id] as boolean"
    />
    <Button
      v-show="argument.default !== undefined"
      aria-label="Reset"
      title="Reset"
      size="icon"
      variant="outline"
      @click="inputStore.reset(argument.id)"
    >
      <LucideRotateCcw />
    </Button>
  </div>
</template>
