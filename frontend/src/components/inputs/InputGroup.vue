<script setup lang="ts">
import {
  Table,
  TableBody,
  TableHead,
  TableHeader,
  TableRow,
  TableCell,
} from "@/components/ui/table";

import { InputGroup } from "@/types/protocol";
import ArgumentFloat from "./ArgumentFloat.vue";
import ArgumentInt from "./ArgumentInt.vue";
import ArgumentBool from "./ArgumentBool.vue";
import ArgumentString from "./ArgumentString.vue";
import ArgumentSelect from "./ArgumentSelect.vue";

const props = defineProps<{
  group: InputGroup;
}>();
</script>

<template>
  <div>
    <h3>{{ props.group.name }}</h3>
    <Table>
      <TableHeader>
        <TableRow>
          <TableHead>Name</TableHead>
          <TableHead>Value</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        <TableRow v-for="input in props.group.inputs">
          <TableCell>
            {{ input.label }}
            <div class="text-xs text-gray-500 whitespace-pre-line">
              {{ input.description }}
            </div>
          </TableCell>
          <TableCell>
            <ArgumentFloat v-if="input.type === 'float'" :argument="input" />
            <ArgumentInt v-else-if="input.type === 'int'" :argument="input" />
            <ArgumentBool v-else-if="input.type === 'bool'" :argument="input" />
            <ArgumentString
              v-else-if="input.type === 'string'"
              :argument="input"
            />
            <ArgumentSelect
              v-else-if="input.type === 'select'"
              :argument="input"
            />
          </TableCell>
        </TableRow>
      </TableBody>
    </Table>
  </div>
</template>
