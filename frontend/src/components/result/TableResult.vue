<script setup lang="ts">
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { TableResult } from "@/types/protocol";
import { cn } from "cn";

const { arg } = defineProps<{ arg: TableResult }>();
</script>

<template>
  <TableCell>
    <Table>
      <TableHeader>
        <TableRow>
          <TableHead v-for="col in arg.value.columns">
            {{ col.label }}
            <span v-show="!!col.unit"> ({{ col.unit }}) </span>
          </TableHead>
        </TableRow>
      </TableHeader>

      <TableBody>
        <TableRow v-for="row in arg.value.rows">
          <TableCell
            v-for="col in arg.value.columns"
            :class="
              cn({
                'text-right': typeof row[col.id] === 'number',
                'text-center': typeof row[col.id] === 'boolean',
              })
            "
          >
            {{ row[col.id] }}
          </TableCell>
        </TableRow>
      </TableBody>
    </Table>
  </TableCell>
  <TableCell />
</template>
