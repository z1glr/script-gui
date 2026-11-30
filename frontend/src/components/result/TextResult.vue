<script setup lang="ts">
import { TableCell } from "@/components/ui/table";
import { TextResult } from "@/types/protocol";

const { arg } = defineProps<{ arg: TextResult }>();
</script>

<template>
  <TableCell class="whitespace-pre">{{ arg.value }}</TableCell>
  <TableCell />
</template>
