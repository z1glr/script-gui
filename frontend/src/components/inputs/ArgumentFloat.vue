<script setup lang="ts">
import {
  InputGroupAddon,
  InputGroup,
  InputGroupButton,
  InputGroupInput,
} from "@/components/ui/input-group";
import { LucideRotateCcw } from "@lucide/vue";
import { FloatInput } from "@/types/protocol";
import { useValueStore } from "@/stores/valueStore";

const { argument } = defineProps<{ argument: FloatInput }>();

const inputStore = useValueStore();
</script>

<template>
  <InputGroup>
    <InputGroupInput
      v-model="inputStore.inputs[argument.id]"
      type="number"
      class="invalid:text-red-500"
      :min="argument.min?.toString()"
      :max="argument.max?.toString()"
      :step="argument.step ?? 'any'"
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
