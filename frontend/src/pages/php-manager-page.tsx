import { useEffect, useState } from 'react';
import { toast } from 'sonner';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Switch } from '@/components/ui/switch';
import { Badge } from '@/components/ui/badge';
import {
  GetServiceVersions,
  GetActiveServiceVersion,
  SetServiceVersion,
  InstallPHP,
  UninstallPHP,
  ListPHPExtensions,
  TogglePHPExtension,
  GetPHPConfig,
  SetPHPConfig,
} from '../../wailsjs/go/main/App';

interface ExtensionItem {
  name: string;
  enabled: boolean;
}

export function PhpManagerPage() {
  const [versions, setVersions] = useState<string[]>([]);
  const [activeVersion, setActiveVersion] = useState<string>('');
  const [selectedVersion, setSelectedVersion] = useState<string>('');
  const [installVersion, setInstallVersion] = useState<string>('');
  const [extensions, setExtensions] = useState<ExtensionItem[]>([]);
  const [config, setConfig] = useState<Record<string, string>>({});
  const [configKey, setConfigKey] = useState('');
  const [configVal, setConfigVal] = useState('');
  const [loading, setLoading] = useState(false);

  const loadVersions = async () => {
    try {
      const [vers, active] = await Promise.all([
        GetServiceVersions('php-fpm'),
        GetActiveServiceVersion('php-fpm'),
      ]);
      setVersions(vers || []);
      setActiveVersion(active || '');
      if (!selectedVersion && (active || vers?.[0])) {
        setSelectedVersion(active || vers[0]);
      }
    } catch (err) {
      toast.error(`Failed to load PHP versions: ${err}`);
    }
  };

  const loadVersionDetails = async (ver: string) => {
    if (!ver) return;
    try {
      const [exts, cfg] = await Promise.all([
        ListPHPExtensions(ver).catch(() => []),
        GetPHPConfig(ver).catch(() => ({})),
      ]);
      setExtensions(exts || []);
      setConfig(cfg || {});
    } catch (err) {
      toast.error(`Failed to load PHP ${ver} details: ${err}`);
    }
  };

  useEffect(() => {
    loadVersions();
  }, []);

  useEffect(() => {
    if (selectedVersion) {
      loadVersionDetails(selectedVersion);
    }
  }, [selectedVersion]);

  const handleInstall = async () => {
    if (!installVersion.trim()) return;
    setLoading(true);
    try {
      const res = await InstallPHP(installVersion.trim());
      toast[res.level === 'error' ? 'error' : 'success'](res.message);
      setInstallVersion('');
      await loadVersions();
    } finally {
      setLoading(false);
    }
  };

  const handleUninstall = async (ver: string) => {
    setLoading(true);
    try {
      const res = await UninstallPHP(ver, []);
      if (res.level === 'warning') toast.warning(res.message);
      else if (res.level === 'error') toast.error(res.message);
      else toast.success(res.message);
      await loadVersions();
    } finally {
      setLoading(false);
    }
  };

  const handleSetActive = async (ver: string) => {
    const res = await SetServiceVersion('php-fpm', ver);
    toast[res.level === 'error' ? 'error' : 'success'](res.message);
    await loadVersions();
  };

  const handleToggleExt = async (ext: string, enable: boolean) => {
    if (!selectedVersion) return;
    const res = await TogglePHPExtension(selectedVersion, ext, enable);
    toast[res.level === 'error' ? 'error' : 'success'](res.message);
    await loadVersionDetails(selectedVersion);
  };

  const handleSaveConfig = async () => {
    if (!selectedVersion || !configKey.trim()) return;
    const res = await SetPHPConfig(selectedVersion, configKey.trim(), configVal.trim());
    toast[res.level === 'error' ? 'error' : 'success'](res.message);
    setConfigKey('');
    setConfigVal('');
    await loadVersionDetails(selectedVersion);
  };

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold tracking-tight">PHP Manager</h1>
        <p className="text-sm text-muted-foreground">
          Install, uninstall, toggle extensions, and edit php.ini
        </p>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Installed Versions</CardTitle>
          <CardDescription>Install via OS package manager or switch active PHP-FPM version</CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="flex gap-2">
            <Input
              placeholder="e.g. 8.4"
              value={installVersion}
              onChange={(e) => setInstallVersion(e.target.value)}
              className="max-w-xs"
            />
            <Button onClick={handleInstall} disabled={loading || !installVersion.trim()}>
              Install PHP
            </Button>
          </div>

          <div className="space-y-2">
            {versions.map((ver) => (
              <div key={ver} className="flex items-center justify-between rounded-md border p-3">
                <div className="flex items-center gap-2">
                  <span className="font-medium">PHP {ver}</span>
                  {ver === activeVersion && <Badge>Active</Badge>}
                </div>
                <div className="flex gap-2">
                  <Button
                    variant={selectedVersion === ver ? 'secondary' : 'outline'}
                    size="sm"
                    onClick={() => setSelectedVersion(ver)}
                  >
                    Manage
                  </Button>
                  {ver !== activeVersion && (
                    <Button size="sm" onClick={() => handleSetActive(ver)}>
                      Set Active
                    </Button>
                  )}
                  <Button
                    variant="destructive"
                    size="sm"
                    disabled={loading}
                    onClick={() => handleUninstall(ver)}
                  >
                    Uninstall
                  </Button>
                </div>
              </div>
            ))}
          </div>
        </CardContent>
      </Card>

      {selectedVersion && (
        <div className="grid gap-6 md:grid-cols-2">
          <Card>
            <CardHeader>
              <CardTitle>Extensions (PHP {selectedVersion})</CardTitle>
            </CardHeader>
            <CardContent className="space-y-2">
              {extensions.length === 0 ? (
                <p className="text-sm text-muted-foreground">No extensions found in php.ini</p>
              ) : (
                extensions.map((ext) => (
                  <div key={ext.name} className="flex items-center justify-between py-1">
                    <span className="text-sm">{ext.name}</span>
                    <Switch
                      checked={ext.enabled}
                      onCheckedChange={(checked) => handleToggleExt(ext.name, checked)}
                    />
                  </div>
                ))
              )}
            </CardContent>
          </Card>

          <Card>
            <CardHeader>
              <CardTitle>php.ini Config (PHP {selectedVersion})</CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="flex gap-2">
                <Input
                  placeholder="Key (e.g. memory_limit)"
                  value={configKey}
                  onChange={(e) => setConfigKey(e.target.value)}
                />
                <Input
                  placeholder="Value (e.g. 512M)"
                  value={configVal}
                  onChange={(e) => setConfigVal(e.target.value)}
                />
                <Button onClick={handleSaveConfig} disabled={!configKey.trim()}>
                  Save
                </Button>
              </div>
              <div className="max-h-64 space-y-1 overflow-y-auto text-sm">
                {Object.entries(config).map(([k, v]) => (
                  <div
                    key={k}
                    className="flex justify-between rounded px-2 py-1 hover:bg-muted cursor-pointer"
                    onClick={() => {
                      setConfigKey(k);
                      setConfigVal(v);
                    }}
                  >
                    <span className="font-mono">{k}</span>
                    <span className="font-mono text-muted-foreground">{v}</span>
                  </div>
                ))}
              </div>
            </CardContent>
          </Card>
        </div>
      )}
    </div>
  );
}
