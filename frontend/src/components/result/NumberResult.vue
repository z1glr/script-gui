<script setup lang="ts">
import { TableCell } from "@/components/ui/table";
import { NumberResult } from "@/types/protocol";

const { arg } = defineProps<{ arg: NumberResult }>();
</script>

<template>
  <TableCell class="text-right">{{ arg.value }}</TableCell>
  <TableCell>{{ arg.unit }}</TableCell>
</template>
