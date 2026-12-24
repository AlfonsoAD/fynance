<script setup lang="ts">
import { Link } from '@inertiajs/vue3';
import { computed } from 'vue';
import AppLayout from '@/layouts/AppLayout.vue';
import type { Workspace } from '@/types';

const props = defineProps<{ workspace: Workspace }>();
const items = computed(() => [
    {
        href: `/w/${props.workspace.id}/budget`,
        label: 'Presupuesto',
        note: 'Cuánto quieres gastar al mes y cuánto queda',
    },
    { href: `/w/${props.workspace.id}/accounts`, label: 'Cuentas', note: 'Dónde está el dinero y cuánto hay' },
    { href: `/w/${props.workspace.id}/categories`, label: 'Categorías', note: 'En qué se gasta y de dónde entra' },
    ...(props.workspace.kind === 'family'
        ? [
              {
                  href: `/w/${props.workspace.id}/contributions`,
                  label: 'Aportaciones',
                  note: 'Cuánto pone cada quien y qué falta',
              },
              { href: `/w/${props.workspace.id}/members`, label: 'Integrantes', note: 'Quién participa en el hogar' },
          ]
        : []),
    { href: '/profile', label: 'Tu perfil y colores', note: 'Elige el color de Personal y Familia' },
]);
</script>

<template>
    <AppLayout title="Más" :workspace="workspace" section="more">
        <ul class="max-w-[640px] pt-2">
            <li v-for="item in items" :key="item.href">
                <Link :href="item.href" class="row group">
                    <span>
                        <span class="block font-semibold group-hover:underline">{{ item.label }}</span>
                        <span class="text-[15px] text-muted">{{ item.note }}</span>
                    </span>
                </Link>
            </li>
        </ul>
        <Link href="/logout" method="post" as="button" class="link mt-6">Salir</Link>
    </AppLayout>
</template>
