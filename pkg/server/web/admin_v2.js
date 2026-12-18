/* =========================================================
   IPTV MANAGER v2.0 — STATISTICS & SETTINGS FRONTEND
   ========================================================= */
(function () {
    const v2State = {
        statsRange: '24h',
        statsData: null,
        healthLogs: [],
        settings: null,
        charts: {
            activity: null,
            traffic: null,
            latency: null
        },
        statsTimer: null
    };

    function fmtDuration(sec) {
        sec = Math.max(0, Math.floor(Number(sec) || 0));
        if (sec < 60) return sec + 's';
        const m = Math.floor(sec / 60);
        if (m < 60) return m + 'm ' + (sec % 60) + 's';
        const h = Math.floor(m / 60);
        if (h < 24) return h + 'h ' + (m % 60) + 'm';
        const d = Math.floor(h / 24);
        return d + 'd ' + (h % 24) + 'h';
    }

    function esc(str) {
        return String(str == null ? '' : str)
            .replace(/&/g, '&amp;')
            .replace(/</g, '&lt;')
            .replace(/>/g, '&gt;')
            .replace(/"/g, '&quot;');
    }

    function fmtTime(isoOrUnix) {
        if (!isoOrUnix) return '--';
        const d = typeof isoOrUnix === 'number' ? new Date(isoOrUnix * 1000) : new Date(isoOrUnix);
        if (isNaN(d.getTime())) return String(isoOrUnix);
        const use12 = v2State.settings && v2State.settings.appearance && v2State.settings.appearance.time_format === '12h';
        return d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', hour12: use12 });
    }

    function fmtDateTime(iso) {
        if (!iso) return '--';
        const d = new Date(iso);
        if (isNaN(d.getTime())) return String(iso);
        const use12 = v2State.settings && v2State.settings.appearance && v2State.settings.appearance.time_format === '12h';
        return d.toLocaleString([], { month: 'short', day: '2-digit', hour: '2-digit', minute: '2-digit', hour12: use12 });
    }

    window.openHealthAlertsShortcut = function () {
        if (typeof window.switchTab === 'function') {
            window.switchTab('statistics');
        }
        setTimeout(() => {
            const el = document.getElementById('statsHealthLogsCard');
            if (el) el.scrollIntoView({ behavior: 'smooth', block: 'start' });
        }, 120);
    };

    // ---------------------------------------------------------
    // Statistics Dashboard
    // ---------------------------------------------------------
    window.setStatsRange = function (range) {
        v2State.statsRange = range;
        document.querySelectorAll('#statsRangeControl .seg-btn').forEach(b => {
            b.classList.toggle('active', b.dataset.range === range);
        });
        window.loadStatistics();
    };

    window.probeStatsProviders = async function () {
        const btn = document.getElementById('statsProbeBtn');
        if (btn) btn.disabled = true;
        try {
            const res = await fetch(`/admin/api/v2/stats/probe?range=${encodeURIComponent(v2State.statsRange)}`, { method: 'POST' });
            if (res.ok) {
                const data = await res.json();
                renderStatistics(data);
            }
        } catch (err) {
            console.error('Probe failed:', err);
        } finally {
            if (btn) btn.disabled = false;
        }
    };

    window.loadStatistics = async function () {
        try {
            const res = await fetch(`/admin/api/v2/stats?range=${encodeURIComponent(v2State.statsRange)}`);
            if (!res.ok) return;
            const data = await res.json();
            renderStatistics(data);
        } catch (err) {
            console.error('Failed to load statistics:', err);
        }
    };

    function renderStatistics(data) {
        v2State.statsData = data;
        const kpi = data.kpi || {};

        // KPI 1: Active Connections
        const activeConn = kpi.active_connections || 0;
        const maxCap = kpi.max_capacity || 10;
        const loadPct = Math.round(kpi.load_pct || 0);
        setText('kpiActiveConn', activeConn);
        setText('kpiActiveBreakdown', `${kpi.active_users || 0} users · ${kpi.active_live || 0} Live · ${kpi.active_movie || 0} VOD · ${kpi.active_series || 0} Series`);
        const loadBar = document.getElementById('kpiLoadBar');
        if (loadBar) loadBar.style.width = `${Math.min(100, loadPct)}%`;
        setText('kpiLoadLabel', `${loadPct}% of ${maxCap} capacity`);

        // KPI 2: Uptime
        setText('kpiUptimePct', `${(kpi.uptime_pct != null ? kpi.uptime_pct : 100).toFixed(1)}%`);
        setText('kpiOnlineProviders', `${kpi.online_providers || 0} / ${kpi.total_providers || 0} providers online`);
        setText('kpiProxyUptime', `Proxy uptime: ${fmtDuration(kpi.proxy_uptime_sec || 0)}`);

        // KPI 3: Latency
        const avgLat = kpi.avg_latency_ms || 0;
        setText('kpiAvgLatency', avgLat > 0 ? `${avgLat} ms` : '-- ms');
        setText('kpiLatencyStatus', avgLat > 800 ? 'Elevated latency detected' : avgLat > 0 ? 'Nominal response time' : 'Awaiting first probe');

        // KPI 4: Catalog Health
        setText('kpiCatalogTotal', (kpi.catalog_total || 0).toLocaleString());
        setText('kpiCatalogBreakdown', `${kpi.catalog_live || 0} Live · ${kpi.catalog_movie || 0} Movies · ${kpi.catalog_series || 0} Series`);

        // Health Logs + Bell dot
        v2State.healthLogs = Array.isArray(data.health_logs) ? data.health_logs : [];
        const errCount = v2State.healthLogs.filter(l => l.level === 'error' || l.level === 'warn').length;
        setText('kpiCatalogErrors', `${errCount} recent alerts`);
        const bellDot = document.getElementById('v2BellDot');
        if (bellDot) bellDot.style.display = errCount > 0 ? 'block' : 'none';

        renderStatsCharts(data);
        renderTopContentTable(data.top_content || []);
        renderUserActivityTable(data.user_activity || []);
        window.renderHealthLogs();
    }

    function getChartColors() {
        const style = getComputedStyle(document.documentElement);
        return {
            primary: style.getPropertyValue('--color-primary').trim() || '#10B981',
            text: style.getPropertyValue('--text-secondary').trim() || '#94A3B8',
            grid: style.getPropertyValue('--border-subtle').trim() || 'rgba(148,163,184,0.15)'
        };
    }

    function renderStatsCharts(data) {
        if (typeof window.Chart === 'undefined') return;
        const colors = getChartColors();

        // 1. Connections Activity Line Chart
        const actCtx = document.getElementById('statsActivityChart');
        if (actCtx) {
            const pts = Array.isArray(data.activity_series) ? data.activity_series : [];
            const labels = pts.map(p => fmtTime(p.ts));
            const totals = pts.map(p => p.total);
            const live = pts.map(p => p.live);

            if (v2State.charts.activity) v2State.charts.activity.destroy();
            v2State.charts.activity = new window.Chart(actCtx, {
                type: 'line',
                data: {
                    labels,
                    datasets: [
                        {
                            label: 'Total Streams',
                            data: totals,
                            borderColor: colors.primary,
                            backgroundColor: 'rgba(16, 185, 129, 0.14)',
                            fill: true,
                            tension: 0.35,
                            pointRadius: pts.length > 40 ? 0 : 3
                        },
                        {
                            label: 'Live TV',
                            data: live,
                            borderColor: '#06B6D4',
                            backgroundColor: 'transparent',
                            borderDash: [4, 4],
                            tension: 0.35,
                            pointRadius: 0
                        }
                    ]
                },
                options: {
                    responsive: true,
                    maintainAspectRatio: false,
                    plugins: { legend: { labels: { color: colors.text } } },
                    scales: {
                        x: { ticks: { color: colors.text, maxTicksLimit: 8 }, grid: { color: colors.grid } },
                        y: { beginAtZero: true, ticks: { color: colors.text, precision: 0 }, grid: { color: colors.grid } }
                    }
                }
            });
        }

        // 2. Traffic Breakdown Donut Chart
        const trafCtx = document.getElementById('statsTrafficChart');
        if (trafCtx) {
            const tr = data.traffic || {};
            const vals = [tr.live || 0, tr.movie || 0, tr.series || 0];
            const hasTraffic = vals.some(v => v > 0);
            if (v2State.charts.traffic) v2State.charts.traffic.destroy();
            v2State.charts.traffic = new window.Chart(trafCtx, {
                type: 'doughnut',
                data: {
                    labels: ['Live TV', 'Movies (VOD)', 'Series'],
                    datasets: [{
                        data: hasTraffic ? vals : [1, 0, 0],
                        backgroundColor: hasTraffic
                            ? [colors.primary, '#06B6D4', '#8B5CF6']
                            : ['rgba(148,163,184,0.2)', 'rgba(148,163,184,0.1)', 'rgba(148,163,184,0.1)'],
                        borderWidth: 0
                    }]
                },
                options: {
                    responsive: true,
                    maintainAspectRatio: false,
                    cutout: '66%',
                    plugins: {
                        legend: { position: 'bottom', labels: { color: colors.text, padding: 14 } }
                    }
                }
            });
        }

        // 3. Provider Latency Comparison Bar Chart
        const latCtx = document.getElementById('statsLatencyChart');
        if (latCtx) {
            const providers = Array.isArray(data.providers) ? data.providers : [];
            const labels = providers.map(p => (p.is_primary ? '★ ' : '') + p.name);
            const latencies = providers.map(p => p.latency_ms || 0);
            const bgColors = providers.map(p => !p.online ? '#EF4444' : p.latency_ms > 800 ? '#F59E0B' : colors.primary);

            if (v2State.charts.latency) v2State.charts.latency.destroy();
            v2State.charts.latency = new window.Chart(latCtx, {
                type: 'bar',
                data: {
                    labels: labels.length ? labels : ['No Providers'],
                    datasets: [{
                        label: 'Latency (ms)',
                        data: latencies.length ? latencies : [0],
                        backgroundColor: bgColors.length ? bgColors : [colors.primary],
                        borderRadius: 6,
                        maxBarThickness: 48
                    }]
                },
                options: {
                    responsive: true,
                    maintainAspectRatio: false,
                    plugins: { legend: { display: false } },
                    scales: {
                        x: { ticks: { color: colors.text }, grid: { display: false } },
                        y: { beginAtZero: true, ticks: { color: colors.text }, grid: { color: colors.grid } }
                    }
                }
            });
        }
    }

    function renderTopContentTable(rows) {
        const tbody = document.getElementById('statsTopContentBody');
        if (!tbody) return;
        if (!rows.length) {
            tbody.innerHTML = '<tr><td colspan="5" class="v2-empty-cell">No viewing sessions recorded yet.</td></tr>';
            return;
        }
        tbody.innerHTML = rows.map((r, i) => `
            <tr>
                <td><strong>#${i + 1}</strong></td>
                <td>${esc(r.name)}</td>
                <td><span class="v2-badge ${esc(r.type)}">${esc(r.type)}</span></td>
                <td>${r.sessions || 0}</td>
                <td>${fmtDuration(r.total_seconds || 0)}</td>
            </tr>
        `).join('');
    }

    function renderUserActivityTable(rows) {
        const tbody = document.getElementById('statsUserActivityBody');
        if (!tbody) return;
        if (!rows.length) {
            tbody.innerHTML = '<tr><td colspan="5" class="v2-empty-cell">No user activity yet.</td></tr>';
            return;
        }
        tbody.innerHTML = rows.map(u => {
            const limitBadge = u.limit_reached
                ? `<span class="v2-badge limit">Limit (${u.active_connections}/${u.max_connections})</span>`
                : `<span class="v2-badge ok">${u.active_connections}/${u.max_connections || '∞'} active</span>`;
            const deviceIp = [u.last_ip || '--', u.last_device || ''].filter(Boolean).join(' · ');
            return `
                <tr>
                    <td><strong>${esc(u.username)}</strong></td>
                    <td>${u.recent_connections || 0}</td>
                    <td>${fmtDuration(u.avg_duration_sec || 0)}</td>
                    <td class="mono" style="font-size:0.75rem;">${esc(deviceIp)}</td>
                    <td>${limitBadge}</td>
                </tr>
            `;
        }).join('');
    }

    window.renderHealthLogs = function () {
        const tbody = document.getElementById('statsHealthLogsBody');
        if (!tbody) return;
        const lvl = (document.getElementById('healthLogLevelFilter')?.value || 'ALL').toLowerCase();
        const cat = (document.getElementById('healthLogCatFilter')?.value || 'ALL').toLowerCase();
        const q = (document.getElementById('healthLogSearch')?.value || '').trim().toLowerCase();

        const filtered = v2State.healthLogs.filter(e => {
            if (lvl !== 'all' && (e.level || '').toLowerCase() !== lvl) return false;
            if (cat !== 'all' && (e.category || '').toLowerCase() !== cat) return false;
            if (q && !(`${e.source} ${e.message} ${e.category}`.toLowerCase().includes(q))) return false;
            return true;
        });

        if (!filtered.length) {
            tbody.innerHTML = '<tr><td colspan="5" class="v2-empty-cell">No matching health events.</td></tr>';
            return;
        }
        tbody.innerHTML = filtered.slice(0, 100).map(e => `
            <tr>
                <td class="mono" style="font-size:0.75rem; white-space:nowrap;">${esc(fmtDateTime(e.timestamp))}</td>
                <td><span class="v2-badge ${esc(e.level)}">${esc(e.level)}</span></td>
                <td>${esc(e.category)}</td>
                <td><strong>${esc(e.source)}</strong></td>
                <td>${esc(e.message)}</td>
            </tr>
        `).join('');
    };

    // ---------------------------------------------------------
    // Settings Control Center
    // ---------------------------------------------------------
    window.switchSettingsSection = function (section) {
        const panel = document.getElementById(`settingsPanel-${section}`);
        const isMobile = window.matchMedia && window.matchMedia('(max-width: 820px)').matches;
        if (isMobile && panel) {
            panel.classList.toggle('active');
        } else {
            document.querySelectorAll('.v2-settings-nav-item').forEach(b => {
                b.classList.toggle('active', b.dataset.section === section);
            });
            document.querySelectorAll('.v2-settings-panel').forEach(p => p.classList.remove('active'));
            if (panel) panel.classList.add('active');
        }

        if (section === 'system') {
            window.loadV2SystemHealth();
            window.loadV2SystemLogs();
        }
    };

    function applyAppearanceTokens(app) {
        if (!app) return;
        const root = document.documentElement;
        if (app.accent_color) root.setAttribute('data-accent', app.accent_color);
        if (app.density) root.setAttribute('data-density', app.density);
        if (app.theme && window.ThemeManager && typeof window.ThemeManager.setMode === 'function') {
            const current = root.getAttribute('data-theme-mode');
            if (current !== app.theme) {
                window.ThemeManager.setMode(app.theme);
            }
        }
    }

    window.previewAppearanceChange = function () {
        const theme = document.getElementById('setAppTheme')?.value;
        const accent = document.getElementById('setAppAccent')?.value;
        const density = document.getElementById('setAppDensity')?.value;
        applyAppearanceTokens({ theme, accent_color: accent, density });
    };

    window.loadV2Settings = async function () {
        try {
            const res = await fetch('/admin/api/v2/settings');
            if (!res.ok) return;
            const s = await res.json();
            v2State.settings = s;
            populateSettingsForm(s);
            applyAppearanceTokens(s.appearance);
        } catch (err) {
            console.error('Failed to load v2 settings:', err);
        }
    };

    function populateSettingsForm(s) {
        const a = s.appearance || {};
        setVal('setAppTheme', a.theme || 'dark');
        setVal('setAppAccent', a.accent_color || 'emerald');
        setVal('setAppDensity', a.density || 'comfortable');
        setVal('setAppTimeFormat', a.time_format || '24h');
        setVal('setAppTimezone', a.timezone || 'Local');

        const p = s.proxy_network || {};
        setVal('setProxyMonitorInterval', String(p.monitor_interval_min || 5));
        setVal('setProxyLatencyAlert', p.latency_alert_ms || 800);
        setVal('setProxyStreamTimeout', p.stream_timeout_sec || 15);
        setVal('setProxyReconnectRetries', p.reconnect_retries != null ? p.reconnect_retries : 3);
        setVal('setProxyDefaultMaxConn', p.default_max_connections || 2);
        setChecked('setProxyDetailedLog', p.detailed_access_logging !== false);
        setVal('setProxyIpWhitelist', (p.ip_whitelist || []).join(', '));
        setVal('setProxyIpBlacklist', (p.ip_blacklist || []).join(', '));
        setVal('setProxyAllowedUA', (p.allowed_user_agents || []).join(', '));

        const e = s.epg_catalog || {};
        setVal('setEpgSyncInterval', String(e.sync_interval_hours || 12));
        setVal('setEpgAutoHideOffline', e.auto_hide_offline_after != null ? e.auto_hide_offline_after : 3);
        setVal('setEpgCategoryRule', e.category_naming_rule || 'none');
        setVal('setEpgCacheTTL', e.cache_ttl_hours || 24);
        setChecked('setEpgDeduplicate', !!e.deduplicate_channels);

        const n = s.notifications || {};
        setChecked('setNotifEnabled', !!n.enabled);
        setVal('setNotifDiscord', n.discord_webhook || '');
        setVal('setNotifTgToken', n.telegram_bot_token || '');
        setVal('setNotifTgChat', n.telegram_chat_id || '');
        setVal('setNotifCustomWebhook', n.custom_webhook_url || '');
        setVal('setNotifPeakThreshold', n.alert_on_peak_threshold || 80);
        setChecked('setNotifProviderDown', n.alert_on_provider_down !== false);
        setChecked('setNotifEpgFail', n.alert_on_epg_fail !== false);
        renderApiKeysTable(n.api_keys || []);

        const sys = s.system || {};
        setChecked('setSysAutoBackup', !!sys.auto_backup_enabled);
    }

    function splitList(raw) {
        return String(raw || '')
            .split(/[\n,]+/)
            .map(x => x.trim())
            .filter(Boolean);
    }

    window.saveV2Settings = async function () {
        const payload = {
            appearance: {
                theme: val('setAppTheme') || 'dark',
                accent_color: val('setAppAccent') || 'emerald',
                density: val('setAppDensity') || 'comfortable',
                time_format: val('setAppTimeFormat') || '24h',
                timezone: val('setAppTimezone') || 'Local'
            },
            proxy_network: {
                monitor_interval_min: parseInt(val('setProxyMonitorInterval'), 10) || 5,
                latency_alert_ms: parseInt(val('setProxyLatencyAlert'), 10) || 800,
                stream_timeout_sec: parseInt(val('setProxyStreamTimeout'), 10) || 15,
                reconnect_retries: parseInt(val('setProxyReconnectRetries'), 10) || 0,
                default_max_connections: parseInt(val('setProxyDefaultMaxConn'), 10) || 2,
                detailed_access_logging: checked('setProxyDetailedLog'),
                ip_whitelist: splitList(val('setProxyIpWhitelist')),
                ip_blacklist: splitList(val('setProxyIpBlacklist')),
                allowed_user_agents: splitList(val('setProxyAllowedUA'))
            },
            epg_catalog: {
                sync_interval_hours: parseInt(val('setEpgSyncInterval'), 10) || 12,
                auto_hide_offline_after: parseInt(val('setEpgAutoHideOffline'), 10) || 0,
                category_naming_rule: val('setEpgCategoryRule') || 'none',
                cache_ttl_hours: parseInt(val('setEpgCacheTTL'), 10) || 24,
                deduplicate_channels: checked('setEpgDeduplicate')
            },
            notifications: {
                enabled: checked('setNotifEnabled'),
                discord_webhook: val('setNotifDiscord').trim(),
                telegram_bot_token: val('setNotifTgToken').trim(),
                telegram_chat_id: val('setNotifTgChat').trim(),
                custom_webhook_url: val('setNotifCustomWebhook').trim(),
                alert_on_peak_threshold: parseInt(val('setNotifPeakThreshold'), 10) || 80,
                alert_on_provider_down: checked('setNotifProviderDown'),
                alert_on_epg_fail: checked('setNotifEpgFail')
            },
            system: {
                auto_backup_enabled: checked('setSysAutoBackup'),
                auto_backup_interval_hours: 24
            }
        };

        const btn = document.getElementById('saveAllSettingsBtn');
        if (btn) btn.disabled = true;
        try {
            const res = await fetch('/admin/api/v2/settings', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify(payload)
            });
            if (res.ok) {
                const data = await res.json();
                v2State.settings = data.settings;
                applyAppearanceTokens(data.settings.appearance);
                const status = document.getElementById('settingsSaveStatus');
                if (status) {
                    status.textContent = '✓ Settings saved';
                    status.style.display = 'inline';
                    status.style.color = 'var(--color-primary)';
                    setTimeout(() => { status.style.display = 'none'; }, 2500);
                }
            }
        } catch (err) {
            console.error('Save settings error:', err);
        } finally {
            if (btn) btn.disabled = false;
        }
    };

    function renderApiKeysTable(keys) {
        const tbody = document.getElementById('v2ApiKeysBody');
        if (!tbody) return;
        if (!keys.length) {
            tbody.innerHTML = '<tr><td colspan="4" class="v2-empty-cell">No API keys created yet.</td></tr>';
            return;
        }
        tbody.innerHTML = keys.map(k => `
            <tr>
                <td><strong>${esc(k.name)}</strong></td>
                <td class="mono" style="font-size:0.75rem;">${esc(k.key)}</td>
                <td style="font-size:0.75rem;">${esc(fmtDateTime(k.created_at))}</td>
                <td style="display:flex; gap:6px;">
                    <button type="button" class="btn btn-secondary btn-sm" onclick="copyText('${esc(k.key)}')">Copy</button>
                    <button type="button" class="btn btn-danger btn-sm" onclick="deleteV2ApiKey('${esc(k.id)}')">Revoke</button>
                </td>
            </tr>
        `).join('');
    }

    window.createV2ApiKey = async function () {
        const input = document.getElementById('newApiKeyName');
        const name = (input?.value || '').trim() || 'API Token';
        const res = await fetch('/admin/api/v2/api-keys', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ name })
        });
        if (res.ok) {
            if (input) input.value = '';
            window.loadV2Settings();
        }
    };

    window.deleteV2ApiKey = async function (id) {
        const res = await fetch(`/admin/api/v2/api-keys/${encodeURIComponent(id)}`, { method: 'DELETE' });
        if (res.ok) window.loadV2Settings();
    };

    window.copyText = function (text) {
        if (navigator.clipboard) navigator.clipboard.writeText(text);
    };

    window.testV2Webhook = async function () {
        await fetch('/admin/api/v2/notifications/test', { method: 'POST' });
        alert('Test notification dispatched to configured webhooks.');
    };

    window.forceSyncEPGFromSettings = async function () {
        const res = await fetch('/admin/api/epg-sources/refresh', { method: 'POST' });
        alert(res.ok ? 'EPG sync started in background.' : 'Failed to trigger EPG sync.');
    };

    window.loadV2SystemHealth = async function () {
        try {
            const res = await fetch('/admin/api/v2/system/health');
            if (!res.ok) return;
            const h = await res.json();
            setText('sysCpuVal', `${h.num_cpu || 1} Cores · ${h.goroutines || 0} Goroutines`);
            setText('sysGoInfo', h.go_version || '');
            setText('sysRamVal', `${(h.heap_alloc_mb || 0).toFixed(1)} MB`);
            setText('sysRamSys', `Sys: ${(h.heap_sys_mb || 0).toFixed(1)} MB`);
            const diskPct = Math.round(h.disk_used_pct || 0);
            setText('sysDiskVal', `${(h.disk_used_gb || 0).toFixed(1)} / ${(h.disk_total_gb || 0).toFixed(1)} GB (${diskPct}%)`);
            const bar = document.getElementById('sysDiskBar');
            if (bar) bar.style.width = `${Math.min(100, diskPct)}%`;
            setText('sysUptimeVal', fmtDuration(h.uptime_sec || 0));
            setText('sysOsVal', `${h.os || ''}/${h.arch || ''}`);
        } catch (err) {
            console.error('System health error:', err);
        }
    };

    window.loadV2SystemLogs = async function () {
        const box = document.getElementById('v2SysLogsBox');
        if (!box) return;
        const level = document.getElementById('sysLogLevelFilter')?.value || 'ALL';
        try {
            const res = await fetch(`/admin/api/v2/system/logs?level=${encodeURIComponent(level)}&tail=200`);
            if (!res.ok) return;
            const data = await res.json();
            const entries = Array.isArray(data.entries) ? data.entries : [];
            if (!entries.length) {
                box.innerHTML = '<div class="subtitle">No logs matching filter.</div>';
                return;
            }
            box.innerHTML = entries.map(e => `<div class="v2-log-line ${esc(e.level)}">[${esc(fmtTime(e.timestamp))}] [${esc(e.level)}] ${esc(e.message)}</div>`).join('');
            box.scrollTop = box.scrollHeight;
        } catch (err) {
            box.textContent = 'Failed to load logs.';
        }
    };

    window.downloadV2SystemLogs = function () {
        const level = document.getElementById('sysLogLevelFilter')?.value || 'ALL';
        window.location.href = `/admin/api/v2/system/logs/download?level=${encodeURIComponent(level)}`;
    };

    window.exportV2Backup = function () {
        window.location.href = '/admin/api/v2/backup/export';
    };

    window.importV2Backup = async function (event) {
        const file = event.target.files && event.target.files[0];
        if (!file) return;
        try {
            const text = await file.text();
            const res = await fetch('/admin/api/v2/backup/import', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: text
            });
            if (res.ok) {
                alert('Backup restored successfully. Reloading...');
                window.location.reload();
            } else {
                const err = await res.json();
                alert('Restore failed: ' + (err.error || res.statusText));
            }
        } catch (e) {
            alert('Invalid backup JSON file.');
        } finally {
            event.target.value = '';
        }
    };

    // Helpers
    function setText(id, v) { const el = document.getElementById(id); if (el) el.textContent = v; }
    function val(id) { const el = document.getElementById(id); return el ? el.value : ''; }
    function setVal(id, v) { const el = document.getElementById(id); if (el) el.value = v; }
    function checked(id) { const el = document.getElementById(id); return !!(el && el.checked); }
    function setChecked(id, v) { const el = document.getElementById(id); if (el) el.checked = !!v; }

    // ---------------------------------------------------------
    // Custom Sections, Multi-Import & Link Health Check
    // ---------------------------------------------------------
    const customState = {
        sections: [],
        batches: [],
        channels: [],
        selectedSection: '',
        checking: false,
        checkingBatchId: '',
        checkingSection: '',
        stopCheck: false,
        testingId: '',
        latencyMap: {}
    };

    window.loadCustomOverview = async function () {
        try {
            const res = await fetch('/admin/api/v2/custom/overview');
            if (!res.ok) return;
            const data = await res.json();
            customState.sections = Array.isArray(data.sections) ? data.sections : [];
            customState.batches = Array.isArray(data.batches) ? data.batches : [];
            customState.channels = Array.isArray(data.channels) ? data.channels : [];

            if (!customState.selectedSection || !customState.sections.includes(customState.selectedSection)) {
                customState.selectedSection = customState.sections[0] || '';
            }
            setText('customActiveSectionBadge', customState.selectedSection || 'None');

            setText('customMusicCountBadge', String(customState.channels.length));
            const clearBtn = document.getElementById('btnClearCustomMusic');
            if (clearBtn) clearBtn.style.display = customState.channels.length > 0 ? 'inline-flex' : 'none';

            // Populate destination select
            const existingSel = document.getElementById('customImportExistingSelect');
            if (existingSel) {
                const opts = customState.sections.length ? customState.sections : ['MUSIC | INTERNET'];
                existingSel.innerHTML = opts.map(s => `<option value="${esc(s)}">${esc(s)}</option>`).join('');
            }

            renderCustomImportsTable();
            window.renderCustomChannelsList();
        } catch (err) {
            console.error('Failed to load custom overview:', err);
        }
    };

    function renderCustomImportsTable() {
        const tbody = document.getElementById('customImportsTableBody');
        if (!tbody) return;
        if (!customState.batches.length) {
            tbody.innerHTML = '<tr><td colspan="6" class="v2-empty-cell">No custom imports yet.</td></tr>';
            return;
        }
        tbody.innerHTML = customState.batches.map(b => {
            const dt = b.imported_at ? fmtDateTime(b.imported_at) : '--';
            const unchecked = Math.max(0, (b.total_count || 0) - (b.online_count || 0) - (b.offline_count || 0));
            const statusHtml = `
                <span class="v2-badge ok">${b.online_count || 0} Online</span>
                <span class="v2-badge error">${b.offline_count || 0} Offline</span>
                ${unchecked > 0 ? `<span class="v2-badge warn">${unchecked} Unchecked</span>` : ''}
            `;
            const isBatchTesting = customState.checking && (
                (customState.checkingBatchId && customState.checkingBatchId === b.id) ||
                (!customState.checkingBatchId && (!customState.checkingSection || customState.checkingSection === b.section))
            );
            return `
                <tr class="${isBatchTesting ? 'v2-custom-row-testing' : ''}">
                    <td><strong>${esc(b.section)}</strong>${isBatchTesting ? ' <span class="v2-badge warn" style="margin-left:6px;">Testing...</span>' : ''}</td>
                    <td class="mono" style="font-size:0.76rem;">${esc(b.filename || 'playlist.m3u')}</td>
                    <td style="font-size:0.76rem; white-space:nowrap;">${esc(dt)}</td>
                    <td><strong>${b.total_count || 0}</strong></td>
                    <td><div class="v2-custom-status-line">${statusHtml}</div></td>
                    <td>
                        <div class="v2-custom-actions-right">
                            <span style="display:inline-flex; gap:6px;">
                                <button type="button" class="btn btn-secondary btn-sm" onclick="filterCustomBySection('${esc(b.section)}')">View</button>
                                <button type="button" class="btn btn-test btn-sm" onclick="checkCustomLinks('${esc(b.section)}', '${esc(b.id)}')">Check Links</button>
                            </span>
                            <button type="button" class="btn btn-danger btn-sm" onclick="deleteCustomBatch('${esc(b.id)}', '${esc(b.section)}')">Delete</button>
                        </div>
                    </td>
                </tr>
            `;
        }).join('');
    }

    window.filterCustomBySection = function (section) {
        customState.selectedSection = section;
        setText('customActiveSectionBadge', section || 'None');
        window.renderCustomChannelsList();
        const target = document.getElementById('customChannelsSection');
        if (target) target.scrollIntoView({ behavior: 'smooth', block: 'start' });
    };

    window.renderCustomChannelsList = function () {
        const tbody = document.getElementById('customChannelsTableBody');
        if (!tbody) return;
        const secFilter = customState.selectedSection;
        const stFilter = document.getElementById('customStatusFilter')?.value || 'ALL';
        const q = (document.getElementById('customChannelSearch')?.value || '').trim().toLowerCase();

        const filtered = customState.channels.filter(ch => {
            const sec = ch.category || 'MUSIC | INTERNET';
            if (secFilter && sec !== secFilter) return false;
            const st = ch.status || 'unchecked';
            if (stFilter !== 'ALL' && st !== stFilter) return false;
            if (q && !(`${ch.name} ${ch.url} ${sec}`.toLowerCase().includes(q))) return false;
            return true;
        });

        if (!filtered.length) {
            tbody.innerHTML = '<tr><td colspan="5" class="v2-empty-cell">No matching custom channels.</td></tr>';
            return;
        }
        tbody.innerHTML = filtered.map(ch => {
            const sec = ch.category || 'MUSIC | INTERNET';
            const isTesting = customState.testingId === ch.id;
            const lat = customState.latencyMap[ch.id];
            const st = ch.status || '';
            let badge = '<span class="v2-badge">Unchecked</span>';
            if (isTesting) {
                badge = '<span class="v2-badge warn">Testing...</span>';
            } else if (st === 'online') {
                badge = `<span class="v2-badge ok" title="${lat ? lat + ' ms' : ''}">Online</span>`;
            } else if (st === 'offline') {
                badge = '<span class="v2-badge error">Offline</span>';
            }
            return `
                <tr class="${isTesting ? 'v2-custom-row-testing' : ''}" id="customRow-${esc(ch.id)}">
                    <td><strong>${esc(ch.name)}</strong></td>
                    <td><span class="v2-badge live">${esc(sec)}</span></td>
                    <td class="mono" style="font-size:0.74rem; overflow:hidden; text-overflow:ellipsis; white-space:nowrap;" title="${esc(ch.url)}">${esc(ch.url)}</td>
                    <td>${badge}</td>
                    <td>
                        <div class="v2-custom-actions-right">
                            <button type="button" class="btn btn-danger btn-sm" onclick="deleteSingleCustomChannel('${esc(ch.id)}')">Delete</button>
                        </div>
                    </td>
                </tr>
            `;
        }).join('');
    };

    window.openCustomImportPrompt = function () {
        const fileInput = document.getElementById('customMusicM3UFile');
        if (!fileInput || !fileInput.files || !fileInput.files.length) {
            alert('Please select an .m3u or .m3u8 file first.');
            return;
        }
        const box = document.getElementById('customImportPromptBox');
        if (box) box.style.display = 'block';
    };

    window.closeCustomImportPrompt = function () {
        const box = document.getElementById('customImportPromptBox');
        if (box) box.style.display = 'none';
    };

    window.toggleCustomImportMode = function () {
        const mode = document.querySelector('input[name="customImportMode"]:checked')?.value || 'existing';
        const existingSel = document.getElementById('customImportExistingSelect');
        const newInput = document.getElementById('customImportNewName');
        if (existingSel) existingSel.disabled = mode !== 'existing';
        if (newInput) {
            newInput.disabled = mode !== 'new';
            if (mode === 'new') newInput.focus();
        }
    };

    window.confirmCustomImport = async function () {
        const fileInput = document.getElementById('customMusicM3UFile');
        if (!fileInput || !fileInput.files || !fileInput.files.length) {
            alert('Please select a playlist file.');
            return;
        }
        const mode = document.querySelector('input[name="customImportMode"]:checked')?.value || 'existing';
        const section = mode === 'new'
            ? (document.getElementById('customImportNewName')?.value || '').trim()
            : (document.getElementById('customImportExistingSelect')?.value || 'MUSIC | INTERNET');

        if (!section) {
            alert('Please enter a title for the new section.');
            return;
        }

        const fd = new FormData();
        fd.append('file', fileInput.files[0]);
        fd.append('section', section);

        const btn = document.getElementById('btnConfirmCustomImport');
        if (btn) btn.disabled = true;
        try {
            const res = await fetch('/admin/api/v2/custom/import', { method: 'POST', body: fd });
            const data = await res.json();
            if (!res.ok) {
                alert('Import failed: ' + (data.error || res.statusText));
                return;
            }
            fileInput.value = '';
            const newInput = document.getElementById('customImportNewName');
            if (newInput) newInput.value = '';
            window.closeCustomImportPrompt();
            await window.loadCustomOverview();
            if (typeof window.reloadAll === 'function') window.reloadAll();
        } catch (err) {
            alert('Import error: ' + err.message);
        } finally {
            if (btn) btn.disabled = false;
        }
    };

    window.deleteCustomBatch = async function (batchId, sectionName) {
        if (!confirm(`Delete import batch from "${sectionName}" and all its channels?`)) return;
        const res = await fetch(`/admin/api/v2/custom/batch/${encodeURIComponent(batchId)}`, { method: 'DELETE' });
        if (res.ok) {
            await window.loadCustomOverview();
            if (typeof window.reloadAll === 'function') window.reloadAll();
        }
    };

    window.deleteSingleCustomChannel = async function (id) {
        const res = await fetch(`/admin/api/music-channels/${encodeURIComponent(id)}`, { method: 'DELETE' });
        if (res.ok) window.loadCustomOverview();
    };

    window.stopCustomLinksCheck = function () {
        customState.stopCheck = true;
    };

    window.checkCustomLinks = async function (section, batchId) {
        if (customState.checking) return;
        const targets = customState.channels.filter(ch => {
            if (batchId && !batchId.startsWith('legacy-') && ch.import_id !== batchId) return false;
            if (section && (ch.category || 'MUSIC | INTERNET') !== section) return false;
            return true;
        });
        if (!targets.length) return;

        if (section) {
            customState.selectedSection = section;
            setText('customActiveSectionBadge', section);
        }

        customState.checking = true;
        customState.checkingBatchId = batchId || '';
        customState.checkingSection = section || '';
        customState.stopCheck = false;
        const targetLabel = section ? section : 'All Sections';
        renderCustomImportsTable();
        const box = document.getElementById('customCheckProgress');
        const statusEl = document.getElementById('customCheckStatusText');
        let done = 0, online = 0, offline = 0;

        const updateProgressUI = (current) => {
            const pct = Math.round((done / targets.length) * 100);
            const pending = targets.length - done;
            if (box) {
                box.style.display = 'block';
                box.innerHTML = `
                    <div class="backup-test-progress-header">
                        <div style="display:flex; align-items:center; gap:8px; flex-wrap:wrap;">
                            <strong>Testing Custom Links</strong>
                            <span class="v2-badge live">${esc(targetLabel)}</span>
                            <strong>(${done}/${targets.length})</strong>
                            <span class="subtitle">
                                <span style="color:var(--success);">${online} Online</span> ·
                                <span style="color:var(--danger);">${offline} Offline</span> ·
                                <span>${pending} Pending</span>
                            </span>
                        </div>
                        ${customState.checking ? '<button type="button" class="btn btn-danger btn-sm" onclick="stopCustomLinksCheck()">Stop</button>' : ''}
                    </div>
                    <div class="v2-progress-track" style="margin: 8px 0;">
                        <div class="v2-progress-fill" style="width:${pct}%;"></div>
                    </div>
                    <div class="mono" style="font-size:0.75rem; color:var(--text-secondary);">
                        ${current ? `Testing: <strong>${esc(current.name)}</strong> (${esc(current.url)})` : 'Link verification complete.'}
                    </div>
                `;
            }
            if (statusEl) statusEl.textContent = `${done}/${targets.length} checked · ${online} Online · ${offline} Offline`;
        };

        for (const ch of targets) {
            if (customState.stopCheck) break;
            customState.testingId = ch.id;
            updateProgressUI(ch);
            window.renderCustomChannelsList();

            try {
                const res = await fetch('/admin/api/v2/custom/check-one', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({ id: ch.id })
                });
                if (res.ok) {
                    const r = await res.json();
                    ch.status = r.status;
                    if (r.latency_ms) customState.latencyMap[ch.id] = r.latency_ms;
                    if (r.status === 'online') online++; else offline++;
                } else {
                    ch.status = 'offline';
                    offline++;
                }
            } catch (_) {
                ch.status = 'offline';
                offline++;
            }
            done++;
        }

        customState.testingId = '';
        customState.checking = false;
        customState.checkingBatchId = '';
        customState.checkingSection = '';
        updateProgressUI(null);
        await window.loadCustomOverview();
    };

    // Wrap loadCustomMusicChannels from admin.js so both stay in sync
    window.addEventListener('load', () => {
        if (typeof window.loadCustomMusicChannels === 'function') {
            const orig = window.loadCustomMusicChannels;
            window.loadCustomMusicChannels = async function () {
                await orig.apply(this, arguments);
                return window.loadCustomOverview();
            };
        }
        window.loadCustomOverview();
    });

    document.addEventListener('DOMContentLoaded', () => {
        // Populate EPG sources badge on initial load
        fetch('/admin/api/epg-sources')
            .then(r => r.ok ? r.json() : null)
            .then(d => {
                if (d && Array.isArray(d.sources)) {
                    setText('epgBadge', String(d.sources.length));
                }
            })
            .catch(() => {});

        // Load saved v2 settings silently to apply accent & density on boot
        fetch('/admin/api/v2/settings')
            .then(r => r.ok ? r.json() : null)
            .then(s => {
                if (s) {
                    v2State.settings = s;
                    applyAppearanceTokens(s.appearance);
                }
            })
            .catch(() => {});
    });
})();
