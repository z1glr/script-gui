<script setup lang="ts">
import { SelectInput } from "@/types/protocol";
import { LucideRotateCcw } from "@lucide/vue";
import { useValueStore } from "@/stores/valueStore";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Button } from "@/components/ui/button";

const { argument } = defineProps<{ argument: SelectInput }>();

const inputStore = useValueStore();
</script>

<template>
  <div class="flex gap-2 items-center">
    <Select v-model="inputStore.inputs[argument.id] as number">
      <SelectTrigger class="w-full">
        <SelectValue placeholder="Option auswählen" />
      </SelectTrigger>
      <SelectContent>
        <SelectItem v-for="option in argument.options" :value="option.value"
          >{{ option.label }} ({{ option.value }})</SelectItem
        >
      </SelectContent>
    </Select>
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
