<script setup lang="ts">
import { LucideRotateCcw } from "@lucide/vue";
import { StringInput } from "@/types/protocol";
import { useValueStore } from "@/stores/valueStore";
import {
  InputGroup,
  InputGroupAddon,
  InputGroupButton,
  InputGroupInput,
} from "@/components/ui/input-group";

const { argument } = defineProps<{ argument: StringInput }>();

const inputStore = useValueStore();
</script>

<template>
  <!-- TODO: add multiline or remove from spec -->
  <InputGroup>
    <!-- TODO: style invalid better / together with others -->
    <InputGroupInput
      v-model="inputStore.inputs[argument.id]"
      type="text"
      class="invalid:text-red-500"
      :placeholder="argument.placeholder"
      :minlength="argument.minLength"
      :maxlength="argument.maxLength"
      :pattern="argument.pattern"
    />
    <InputGroupAddon align="inline-end" v-show="argument.default !== undefined">
      <InputGroupButton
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
