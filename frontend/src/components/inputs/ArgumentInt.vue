<script setup lang="ts">
import { LucideRotateCcw } from "@lucide/vue";
import { IntInput } from "@/types/protocol";
import { useValueStore } from "@/stores/valueStore";
import {
  InputGroup,
  InputGroupAddon,
  InputGroupButton,
  InputGroupInput,
} from "@/components/ui/input-group";

const { argument } = defineProps<{ argument: IntInput }>();

const inputStore = useValueStore();
</script>

<template>
  <InputGroup>
    <InputGroupInput
      v-model="inputStore.inputs[argument.id]"
      type="number"
      class="invalid:text-red-500"
      :min="argument.min"
      :max="argument.max"
      :step="argument.step ?? 1"
    />
    <InputGroupAddon align="inline-end">
      {{ argument.unit }}
      <InputGroupButton
        v-show="argument.default !== undefined"
        aria-label="Reset"
        title="Reset"
        size="icon-xs"
        @click="inputStore.reset(argument.id)"
      >
        <LucideRotateCcw />
      </InputGroupButton>
    </InputGroupAddon>
  </InputGroup>
</template>
