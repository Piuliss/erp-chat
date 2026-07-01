<script setup lang="ts">
export type ConnectionFormModel = {
  name: string
  type: string
  connector_type: string
  host: string
  port: number
  database_name: string
  username: string
  password: string
  ssl_mode: string
  schema_allowlist: string
  network: string
  read_only_hint?: boolean
}

const props = defineProps<{
  modelValue: ConnectionFormModel
  testing?: boolean
  testResult?: { ok: boolean; error?: string } | null
}>()

const emit = defineEmits<{
  'update:modelValue': [ConnectionFormModel]
  test: []
  save: []
}>()

const form = computed({
  get: () => props.modelValue,
  set: (v) => emit('update:modelValue', v),
})

const hostHints: Record<string, string> = {
  docker: 'Nombre del servicio en docker-compose (ej. product-db, lumi_db_dev)',
  vpn: 'IP o hostname privado en la VPN',
  pooled: 'Host del pooler: pgbouncer (dev-infra Lumi) o RDS Proxy, puerto 6432',
  public: 'Solo si hay TLS y firewall restrictivo',
}

const lumiDevHint = 'Con make up-lumi: host pgbouncer:6432 o postgres_central:5432 (red infrastructure)'
</script>

<template>
  <div class="connection-form">
    <div class="grid-2">
      <div>
        <label>Nombre de la conexión</label>
        <input v-model="form.name" placeholder="Producción Lumi" />
      </div>
      <div>
        <label>Red / perfil</label>
        <select v-model="form.network">
          <option value="docker">Docker (red interna)</option>
          <option value="vpn">VPN</option>
          <option value="pooled">Pooler (PgBouncer)</option>
          <option value="public">Pública</option>
        </select>
      </div>
    </div>
    <p class="hint">{{ hostHints[form.network] || '' }}</p>
    <p v-if="form.network === 'pooled' || form.type === 'pooled'" class="hint">{{ lumiDevHint }}</p>

    <div class="grid-2">
      <div>
        <label>Tipo de conexión</label>
        <select v-model="form.type">
          <option value="direct">PostgreSQL directo</option>
          <option value="pooled">PostgreSQL vía pooler</option>
        </select>
      </div>
      <div>
        <label>Conector</label>
        <select v-model="form.connector_type">
          <option value="lumi">Lumi ERP</option>
          <option value="generic_pg">PostgreSQL genérico</option>
        </select>
      </div>
    </div>

    <div class="grid-3">
      <div class="span-2">
        <label>Host</label>
        <input v-model="form.host" placeholder="host.docker.internal" />
      </div>
      <div>
        <label>Puerto</label>
        <input v-model.number="form.port" type="number" />
      </div>
    </div>

    <label>Base de datos</label>
    <input v-model="form.database_name" />

    <div class="grid-2">
      <div>
        <label>Usuario</label>
        <input v-model="form.username" />
      </div>
      <div>
        <label>Contraseña</label>
        <input v-model="form.password" type="password" />
      </div>
    </div>

    <div class="grid-2">
      <div>
        <label>SSL mode</label>
        <select v-model="form.ssl_mode">
          <option value="disable">disable</option>
          <option value="require">require</option>
          <option value="verify-full">verify-full</option>
        </select>
      </div>
      <div>
        <label>Schemas (coma)</label>
        <input v-model="form.schema_allowlist" placeholder="public,lumi_analytics" />
      </div>
    </div>

    <label class="readonly-hint">
      <input v-model="form.read_only_hint" type="checkbox" />
      Usar usuario PostgreSQL de solo lectura (GRANT SELECT). Recomendado en producción.
    </label>
    <p class="hint">erp-chat valida SQL read-only; un usuario PG sin permisos de escritura añade defensa en profundidad.</p>

    <div class="actions">
      <button type="button" class="btn btn-secondary" :disabled="testing" @click="emit('test')">
        {{ testing ? 'Probando…' : 'Probar conexión' }}
      </button>
      <slot name="actions" />
    </div>

    <p v-if="testResult" :class="['test-result', testResult.ok ? 'ok' : 'err']">
      {{ testResult.ok ? '✓ Conexión exitosa' : `✗ ${testResult.error || 'Error'}` }}
    </p>
  </div>
</template>

<style scoped>
.connection-form { display: grid; gap: 0.25rem; }
.grid-2 { display: grid; grid-template-columns: 1fr 1fr; gap: 1rem; }
.grid-3 { display: grid; grid-template-columns: 2fr 1fr; gap: 1rem; }
.span-2 { grid-column: span 1; }
.hint { font-size: 0.85rem; color: #64748b; margin: 0.25rem 0 0.75rem; }
.actions { display: flex; gap: 0.5rem; margin-top: 1rem; flex-wrap: wrap; }
.test-result { margin-top: 0.75rem; font-weight: 500; }
.test-result.ok { color: #15803d; }
.test-result.err { color: #dc2626; }
.readonly-hint { display: flex; align-items: center; gap: 0.5rem; font-size: 0.9rem; margin-top: 0.5rem; }
.readonly-hint input { width: auto; margin: 0; }
@media (max-width: 640px) {
  .grid-2, .grid-3 { grid-template-columns: 1fr; }
}
</style>
