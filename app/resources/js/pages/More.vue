<script setup lang="ts">
import { Link } from '@inertiajs/vue3';
import { computed } from 'vue';
import { install, installPrompt, isInstalled } from '@/lib/device';
import { signOut } from '@/lib/push';
import AppLayout from '@/layouts/AppLayout.vue';
import type { Workspace } from '@/types';

const props = defineProps<{ workspace: Workspace }>();
const installed = isInstalled();
const items = computed(() => [
    {
        href: `/w/${props.workspace.id}/budget`,
        label: 'Presupuesto',
        note: 'Cuánto quieres gastar al mes y cuánto queda',
    },
    { href: `/w/${props.workspace.id}/goals`, label: 'Metas', note: 'Para qué estás juntando y cuánto llevas' },
    { href: `/w/${props.workspace.id}/bills`, label: 'Próximos pagos', note: 'Renta, servicios y lo que se repite' },
    {
        href: `/w/${props.workspace.id}/debts`,
        label: 'Deudas y préstamos',
        note: 'Cuánto falta y cuánto se va en intereses',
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
    {
        href: `/w/${props.workspace.id}/export`,
        label: 'Descargar movimientos',
        note: 'Una copia para Excel o Google Sheets',
    },
    { href: '/profile/notifications', label: 'Avisos', note: 'Lo que vence y lo que te toca, sin abrir la app' },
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
        <section v-if="!installed" class="mt-9 max-w-[640px]">
            <h2 class="section-title">Tenla en tu celular</h2>
            <button v-if="installPrompt" type="button" class="btn-secondary mt-4" @click="install">
                Instalar la app
            </button>
            <template v-else>
                <p class="pt-3"><strong>iPhone:</strong> en Safari, toca Compartir y luego Agregar a inicio.</p>
                <p class="pt-2"><strong>Android:</strong> en Chrome, abre el menú y toca Instalar app.</p>
            </template>
        </section>
        <button type="button" class="link mt-6" @click="signOut">Salir</button>
    </AppLayout>
</template>
