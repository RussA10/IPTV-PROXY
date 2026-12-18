/* =========================================================
   IPTV MANAGER v2.0 — STATISTICS & SETTINGS FRONTEND
   ========================================================= */
(function () {
    const v2State = {
        settings: null,
        sysLogsTimer: null,
        sysLogLevel: 'ALL'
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

    function fmtTime(isoOrUnix, withSeconds = false) {
        if (!isoOrUnix) return '--';
        const d = typeof isoOrUnix === 'number' ? new Date(isoOrUnix * 1000) : new Date(isoOrUnix);
        if (isNaN(d.getTime())) return String(isoOrUnix);
        const use12 = v2State.settings && v2State.settings.appearance && v2State.settings.appearance.time_format === '12h';
        const opts = { hour: '2-digit', minute: '2-digit', hour12: use12 };
        if (withSeconds) opts.second = '2-digit';
        return d.toLocaleTimeString([], opts);
    }

    function fmtDateTime(iso) {
        if (!iso) return '--';
        const d = new Date(iso);
        if (isNaN(d.getTime())) return String(iso);
        const use12 = v2State.settings && v2State.settings.appearance && v2State.settings.appearance.time_format === '12h';
        return d.toLocaleString([], { month: 'short', day: '2-digit', hour: '2-digit', minute: '2-digit', hour12: use12 });
    }

    // ---------------------------------------------------------
    // Settings Control Center
    // ---------------------------------------------------------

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
        window.loadV2SystemHealth();
        window.loadV2SystemLogs();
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

        const e = s.epg_catalog || {};
        setVal('setEpgSyncInterval', String(e.sync_interval_hours || 12));
        setVal('setEpgCategoryRule', e.category_naming_rule || 'none');
        setVal('setEpgCacheTTL', e.cache_ttl_hours || 24);
        setChecked('setEpgDeduplicate', !!e.deduplicate_channels);

        const sys = s.system || {};
        setChecked('setSysAutoBackup', !!sys.auto_backup_enabled);
    }

    window.saveV2Settings = async function () {
        const payload = {
            appearance: {
                theme: val('setAppTheme') || 'dark',
                accent_color: val('setAppAccent') || 'emerald',
                density: val('setAppDensity') || 'comfortable',
                time_format: val('setAppTimeFormat') || '24h'
            },
            epg_catalog: {
                sync_interval_hours: parseInt(val('setEpgSyncInterval'), 10) || 12,
                category_naming_rule: val('setEpgCategoryRule') || 'none',
                cache_ttl_hours: parseInt(val('setEpgCacheTTL'), 10) || 24,
                deduplicate_channels: checked('setEpgDeduplicate')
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

    window.toggleV2SysLogsAutoRefresh = function () {
        if (v2State.sysLogsTimer) {
            clearInterval(v2State.sysLogsTimer);
            v2State.sysLogsTimer = null;
        }
        const enabled = !!document.getElementById('sysLogAutoRefresh')?.checked;
        if (!enabled) return;
        window.loadV2SystemLogs();
        v2State.sysLogsTimer = setInterval(() => {
            const tab = document.getElementById('settingsTab');
            if (tab && tab.classList.contains('active')) {
                window.loadV2SystemLogs();
            }
        }, 5000);
    };

    window.setSysLogLevel = function (level) {
        v2State.sysLogLevel = level || 'ALL';
        document.querySelectorAll('#sysLogLevelFilter .seg-btn').forEach(btn => {
            btn.classList.toggle('active', btn.dataset.level === v2State.sysLogLevel);
        });
        window.loadV2SystemLogs();
    };

    window.loadV2SystemLogs = async function () {
        const box = document.getElementById('v2SysLogsBox');
        if (!box) return;
        const wasAtBottom = !box.dataset.loaded || (box.scrollHeight - box.scrollTop - box.clientHeight < 40);
        const level = v2State.sysLogLevel || 'ALL';
        try {
            const res = await fetch(`/admin/api/v2/system/logs?level=${encodeURIComponent(level)}&tail=200`);
            if (!res.ok) return;
            const data = await res.json();
            const entries = Array.isArray(data.entries) ? data.entries : [];
            const last = entries.length ? entries[entries.length - 1] : null;
            const sig = `${level}|${entries.length}|${last ? last.timestamp + '|' + last.message : ''}`;
            if (box.dataset.sig === sig) return;
            box.dataset.sig = sig;
            box.dataset.loaded = '1';
            if (!entries.length) {
                box.innerHTML = '<div class="subtitle">No logs matching filter.</div>';
                return;
            }
            box.innerHTML = entries.map(e => {
                const msg = String(e.message || '').replace(/^(\d{4}[\/-]\d{2}[\/-]\d{2})\s+\d{2}:\d{2}:\d{2}(?:\.\d+)?\s+/, '$1 - ');
                const levelTag = e.level && e.level !== 'INFO' ? `[${esc(e.level)}] ` : '- ';
                return `<div class="v2-log-line ${esc(e.level)}">[${esc(fmtTime(e.timestamp, true))}] ${levelTag}${esc(msg)}</div>`;
            }).join('');
            if (wasAtBottom) box.scrollTop = box.scrollHeight;
        } catch (err) {
            box.textContent = 'Failed to load logs.';
        }
    };

    window.downloadV2SystemLogs = function () {
        const level = v2State.sysLogLevel || 'ALL';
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
