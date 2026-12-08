import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Plus } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { ConfirmDialog } from '@/components/confirm-dialog'
import { StaticDataTable } from '@/components/data-table/static/static-data-table'
import { StaticRowActions } from '@/components/data-table/static/static-row-actions'
import { Button } from '@/components/ui/button'
import { handleServerError } from '@/lib/handle-server-error'

import { SettingsSection } from '../../components/settings-section'
import { deleteProvider, getProviders, saveProvider } from './api'
import { ProviderDialog } from './components/provider-dialog'
import type { ProviderValues } from './lib/provider-schema'
import type { SSOForwardProvider } from './types'

export function SSOForwardSection() {
  const { t } = useTranslation()
  const client = useQueryClient()
  const providers = useQuery({
    queryKey: ['sso-forward-providers'],
    queryFn: getProviders,
  })
  const [editing, setEditing] = useState<SSOForwardProvider | null>(null)
  const [open, setOpen] = useState(false)
  const [deleting, setDeleting] = useState<SSOForwardProvider | null>(null)
  const refresh = () => {
    void client.invalidateQueries({ queryKey: ['sso-forward-providers'] })
    void client.invalidateQueries({ queryKey: ['status'] })
  }
  const save = useMutation({
    mutationFn: (values: ProviderValues) => saveProvider(values, editing?.id),
    onSuccess: () => {
      refresh()
      setOpen(false)
      toast.success(t('Provider saved successfully'))
    },
    onError: (error: unknown) =>
      handleServerError(error, t('Failed to save provider')),
  })
  const remove = useMutation({
    mutationFn: deleteProvider,
    onSuccess: () => {
      refresh()
      setDeleting(null)
      toast.success(t('Provider deleted successfully'))
    },
    onError: (error: unknown) =>
      handleServerError(error, t('Failed to delete provider')),
  })
  const showForm = (provider: SSOForwardProvider | null) => {
    setEditing(provider)
    setOpen(true)
  }

  return (
    <SettingsSection title={t('SSO Forward Providers')}>
      <div className='flex items-center justify-between gap-3'>
        <p className='text-muted-foreground text-sm'>
          {t('Manage SSO Forward providers')}
        </p>
        <Button size='sm' onClick={() => showForm(null)}>
          <Plus className='mr-1.5 size-4' />
          {t('Add Provider')}
        </Button>
      </div>
      {providers.isError && (
        <p role='alert' className='text-destructive py-4'>
          {t('Failed to fetch SSO Forward providers')}
        </p>
      )}
      {providers.isLoading ? (
        <p className='py-8 text-center'>{t('Loading...')}</p>
      ) : (
        !providers.isError && (
          <StaticDataTable
            data={providers.data ?? []}
            getRowKey={(provider) => provider.id}
            emptyContent={t('No SSO Forward providers configured yet.')}
            columns={[
              {
                id: 'name',
                header: t('Name'),
                cell: (provider) => provider.name,
              },
              {
                id: 'slug',
                header: t('Slug'),
                cell: (provider) => provider.slug,
              },
              {
                id: 'enabled',
                header: t('Status'),
                cell: (provider) =>
                  provider.enabled ? t('Enabled') : t('Disabled'),
              },
              {
                id: 'actions',
                header: t('Actions'),
                cell: (provider) => (
                  <StaticRowActions
                    editLabel={t('Edit')}
                    deleteLabel={t('Delete')}
                    menuLabel={t('Open menu')}
                    onEdit={() => showForm(provider)}
                    onDelete={() => setDeleting(provider)}
                  />
                ),
              },
            ]}
          />
        )
      )}
      <ProviderDialog
        open={open}
        onOpenChange={setOpen}
        provider={editing}
        onSubmit={(values) => save.mutate(values)}
        submitting={save.isPending}
      />
      <ConfirmDialog
        open={!!deleting}
        onOpenChange={(next) => !next && setDeleting(null)}
        title={t('Delete Provider')}
        desc={t('Are you sure you want to delete "{{name}}"?', {
          name: deleting?.name ?? '',
        })}
        confirmText={t('Delete')}
        destructive
        isLoading={remove.isPending}
        handleConfirm={() => {
          if (deleting) void remove.mutateAsync(deleting.id)
        }}
      />
    </SettingsSection>
  )
}
