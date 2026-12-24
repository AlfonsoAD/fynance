<script setup lang="ts">
import { computed, ref } from 'vue';
import TextField from '@/components/TextField.vue';
import AppLayout from '@/layouts/AppLayout.vue';
import type { Workspace } from '@/types';

const props = defineProps<{ workspace: Workspace; from: string; to: string }>();
const from = ref(props.from);
const to = ref(props.to);
const isValid = computed(() => !from.value || !to.value || from.value <= to.value);
const url = computed(
    () => `/w/${props.workspace.id}/export/movements.csv?${new URLSearchParams({ from: from.value, to: to.value })}`,
);
</script>

<template>
    <AppLayout title="Descargar movimientos" :workspace="workspace" section="more" :back="`/w/${workspace.id}/more`">
        <div class="grid max-w-[560px] gap-6 pt-6">
            <p>Baja una copia para Excel o Google Sheets. Incluye lo corregido y lo anulado, con su estado.</p>
            <TextField v-model="from" label="Desde" type="date" />
            <TextField
                v-model="to"
                label="Hasta"
                type="date"
                :error="isValid ? undefined : 'Debe ser después de la primera fecha.'"
            />
            <a v-if="isValid" :href="url" download class="btn-primary">Descargar</a>
            <p class="text-[15px] text-muted">
                El archivo queda en tu dispositivo sin contraseña. Guárdalo en un lugar seguro.
            </p>
        </div>
    </AppLayout>
</template>
