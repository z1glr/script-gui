<script setup lang="ts">
import { TableCell, TableRow } from "@/components/ui/table";
import { BoolResult } from "@/types/protocol";

const { arg } = defineProps<{ arg: BoolResult }>();
</script>

<template>
  <TableCell class="text-center">{{ arg.value }}</TableCell>
  <TableCell />
</template>
