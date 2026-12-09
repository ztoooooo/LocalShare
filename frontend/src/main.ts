import "./style.css";
import {
  GetConfig,
  GetStatus,
  StartServer,
  StopServer,
  SetAuthEnabled,
  SetUploadEnabled,
  RefreshToken,
  PickDirectory,
  PickFiles,
  AddFiles,
  AddFolder,
  ListEntries,
  DeleteEntry,
  ClearAll,
  QRCode,
  OpenInBrowser,
} from "../wailsjs/go/main/App";
import type { main } from "../wailsjs/go/models";
import type { share } from "../wailsjs/go/models";
import { OnFileDrop } from "../wailsjs/runtime/runtime";

const GITHUB_URL = "https://github.com/ztoooooo/LocalShare";

/* ---------- 小工具 ---------- */
const $ = <T extends HTMLElement = HTMLElement>(sel: string) => document.querySelector(sel) as T;

function toast(msg: string, isErr = false) {
  const el = $("#toast");
  el.textContent = msg;
  el.classList.toggle("err", isErr);
  el.classList.add("show");
  window.setTimeout(() => el.classList.remove("show"), 2400);
}

function fmtSize(n: number): string {
  if (!n) return "-";
  const units = ["B", "KB", "MB", "GB", "TB"];
  let i = 0;
  let v = n;
  while (v >= 1024 && i < units.length - 1) { v /= 1024; i++; }
  // 字节取整；KB 保留 1 位；MB 及以上保留 2 位并去掉多余的 .00
  const digits = i === 0 ? 0 : i === 1 ? 1 : 2;
  return `${parseFloat(v.toFixed(digits))} ${units[i]}`;
}

function fmtTime(t: string): string {
  if (!t) return "-";
  const d = new Date(t);
  if (isNaN(d.getTime())) return "-";
  const p = (x: number) => String(x).padStart(2, "0");
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}`;
}

const ICONS = {
  share: '<svg viewBox="0 0 24 24"><path d="M18 16.08c-.76 0-1.44.3-1.96.77L8.91 12.7c.05-.23.09-.46.09-.7s-.04-.47-.09-.7l7.05-4.11c.54.5 1.25.81 2.04.81 1.66 0 3-1.34 3-3s-1.34-3-3-3-3 1.34-3 3c0 .24.04.47.09.7L8.04 9.81C7.5 9.31 6.79 9 6 9c-1.66 0-3 1.34-3 3s1.34 3 3 3c.79 0 1.5-.31 2.04-.81l7.12 4.16c-.05.21-.08.43-.08.65 0 1.61 1.31 2.92 2.92 2.92s2.92-1.31 2.92-2.92-1.31-2.92-2.92-2.92z"/></svg>',
  upload: '<svg viewBox="0 0 24 24"><path d="M9 16h6v-6h4l-7-7-7 7h4v6zm-4 2h14v2H5v-2z"/></svg>',
  folder: '<svg viewBox="0 0 24 24" fill="#59a8ff"><path d="M10 4H4c-1.1 0-2 .9-2 2v12c0 1.1.9 2 2 2h16c1.1 0 2-.9 2-2V8c0-1.1-.9-2-2-2h-8l-2-2z"/></svg>',
  file: '<svg viewBox="0 0 24 24" fill="#a1a1aa"><path d="M14 2H6c-1.1 0-2 .9-2 2v16c0 1.1.9 2 2 2h12c1.1 0 2-.9 2-2V8l-6-6zm2 16H8v-2h8v2zm0-4H8v-2h8v2zm-3-5V3.5L18.5 9H13z"/></svg>',
  trash: '<svg viewBox="0 0 24 24" fill="currentColor"><path d="M6 19c0 1.1.9 2 2 2h8c1.1 0 2-.9 2-2V7H6v12zM19 4h-3.5l-1-1h-5l-1 1H5v2h14V4z"/></svg>',
  refresh: '<svg viewBox="0 0 24 24" fill="currentColor"><path d="M17.65 6.35A7.95 7.95 0 0 0 12 4a8 8 0 1 0 7.73 10h-2.08A6 6 0 1 1 12 6c1.66 0 3.14.69 4.22 1.78L13 11h7V4l-2.35 2.35z"/></svg>',
  copy: '<svg viewBox="0 0 24 24" fill="currentColor"><path d="M16 1H4c-1.1 0-2 .9-2 2v14h2V3h12V1zm3 4H8c-1.1 0-2 .9-2 2v14c0 1.1.9 2 2 2h11c1.1 0 2-.9 2-2V7c0-1.1-.9-2-2-2zm0 16H8V7h11v14z"/></svg>',
  browser: '<svg viewBox="0 0 24 24" fill="currentColor"><path d="M19 4H5a2 2 0 0 0-2 2v12a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2V6a2 2 0 0 0-2-2zm0 14H5V8h14v10z"/></svg>',
  addFile: '<svg viewBox="0 0 24 24" fill="currentColor"><path d="M14 2H6c-1.1 0-2 .9-2 2v16c0 1.1.9 2 2 2h12c1.1 0 2-.9 2-2V8l-6-6zm-1 7V3.5L18.5 9H13zM8 13h3v-3h2v3h3v2h-3v3h-2v-3H8v-2z"/></svg>',
  addFolder: '<svg viewBox="0 0 24 24" fill="currentColor"><path d="M20 6h-8l-2-2H4c-1.1 0-1.99.9-1.99 2L2 18c0 1.1.9 2 2 2h16c1.1 0 2-.9 2-2V8c0-1.1-.9-2-2-2zm-1 8h-3v3h-2v-3h-3v-2h3V9h2v3h3v2z"/></svg>',
  gear: '<svg viewBox="0 0 24 24" fill="currentColor"><path d="M19.14 12.94c.04-.3.06-.61.06-.94 0-.32-.02-.64-.07-.94l2.03-1.58a.49.49 0 0 0 .12-.61l-1.92-3.32a.488.488 0 0 0-.59-.22l-2.39.96c-.5-.38-1.03-.7-1.62-.94l-.36-2.54a.484.484 0 0 0-.48-.41h-3.84c-.24 0-.43.17-.47.41l-.36 2.54c-.59.24-1.13.57-1.62.94l-2.39-.96c-.22-.08-.47 0-.59.22L2.74 8.87c-.12.21-.08.47.12.61l2.03 1.58c-.05.3-.09.63-.09.94 0 .31.02.64.07.94l-2.03 1.58a.49.49 0 0 0-.12.61l1.92 3.32c.12.22.37.29.59.22l2.39-.96c.5.38 1.03.7 1.62.94l.36 2.54c.05.24.24.41.48.41h3.84c.24 0 .44-.17.47-.41l.36-2.54c.59-.24 1.13-.56 1.62-.94l2.39.96c.22.08.47 0 .59-.22l1.92-3.32c.12-.22.07-.47-.12-.61l-2.01-1.58zM12 15.6c-1.98 0-3.6-1.62-3.6-3.6s1.62-3.6 3.6-3.6 3.6 1.62 3.6 3.6-1.62 3.6-3.6 3.6z"/></svg>',
  github: '<svg viewBox="0 0 24 24" fill="currentColor"><path d="M12 .5C5.37.5 0 5.78 0 12.29c0 5.21 3.44 9.63 8.21 11.19.6.11.82-.25.82-.57 0-.28-.01-1.02-.02-2-3.34.71-4.04-1.58-4.04-1.58-.55-1.37-1.34-1.74-1.34-1.74-1.09-.73.08-.72.08-.72 1.2.08 1.84 1.21 1.84 1.21 1.07 1.8 2.81 1.28 3.5.98.11-.76.42-1.28.76-1.57-2.67-.3-5.47-1.31-5.47-5.83 0-1.29.47-2.34 1.24-3.17-.12-.3-.53-1.51.12-3.15 0 0 1.01-.32 3.3 1.21a11.5 11.5 0 0 1 6.01 0c2.29-1.53 3.3-1.21 3.3-1.21.65 1.64.24 2.85.12 3.15.77.83 1.24 1.88 1.24 3.17 0 4.53-2.81 5.52-5.49 5.81.43.37.81 1.09.81 2.2 0 1.59-.02 2.87-.02 3.26 0 .32.22.69.83.57A12.05 12.05 0 0 0 24 12.29C24 5.78 18.63.5 12 .5z"/></svg>',
};

/* ---------- 全局状态 ---------- */
interface State {
  running: boolean;
  status: main.Status | null;
  currentIP: string;
  cwd: string; // 当前浏览的相对路径
  entries: share.Entry[];
}
const state: State = { running: false, status: null, currentIP: "", cwd: "", entries: [] };

function currentURL(): string {
  if (!state.status) return "";
  const idx = state.status.ips.indexOf(state.currentIP);
  return state.status.urls[idx >= 0 ? idx : 0] ?? "";
}

/* ---------- 渲染：背景 ---------- */
function renderBg() {
  return '<div class="bg"><div class="blob b1"></div><div class="blob b2"></div><div class="blob b3"></div></div>';
}

/* ---------- 渲染：设置视图 ---------- */
async function renderSetup() {
  const cfg = await GetConfig();
  $("#app").innerHTML = `
    ${renderBg()}
    <div class="wrap view wrap-setup">
      <div class="hero glass">
        <div class="logo">${ICONS.share}</div>
        <div class="htxt">
          <h1>局域网文件分享</h1>
          <p class="sub">同一网络下的设备可通过浏览器访问和下载共享文件</p>
        </div>
        <div class="status-pill"><span class="dot"></span>未启动</div>
      </div>

      <div class="glass setup-card">
        <h2>共享设置</h2>
        <p class="lead">配置开放端口与共享文件存放目录，启动后即可在局域网内访问</p>

        <div class="field">
          <label>开放端口</label>
          <input id="port" class="input" type="number" min="1024" max="65535" value="${cfg.port}" placeholder="1024–65535">
          <div class="hint">局域网设备将通过该端口访问，默认 18081</div>
        </div>

        <div class="field">
          <label>共享文件存放目录</label>
          <div class="dir-row">
            <input id="shareDir" class="input" type="text" value="${cfg.shareDir}" placeholder="选择上传文件的存放目录">
            <button class="btn" id="pickDir">浏览</button>
          </div>
          <div class="hint">上传与复制的文件将保存在这里，默认可执行文件同级 localShareData 目录</div>
        </div>

        <div class="setup-note">访问令牌与访客上传权限，可在启动后点击右上角「共享设置」调整</div>

        <div class="setup-actions">
          <button class="btn btn-primary btn-lg" id="startBtn">启动共享服务</button>
        </div>
        <div class="error-banner" id="setupErr"></div>
      </div>
      <footer class="app-footer">
        <button class="github-link" id="githubBtn">${ICONS.github}<span>GitHub · ztoooooo/LocalShare</span></button>
      </footer>
    </div>
    <div class="toast" id="toast"></div>
  `;

  $("#pickDir").onclick = async () => {
    const d = await PickDirectory();
    if (d) ($("#shareDir") as HTMLInputElement).value = d;
  };
  $("#githubBtn").onclick = () => OpenInBrowser(GITHUB_URL);
  $("#startBtn").onclick = async () => {
    const port = Number(($("#port") as HTMLInputElement).value);
    const dir = ($("#shareDir") as HTMLInputElement).value.trim();
    const errEl = $("#setupErr");
    errEl.classList.remove("show");
    try {
      const st = await StartServer(port, dir);
      state.running = true;
      state.status = st;
      state.currentIP = st.ips[0] ?? "";
      state.cwd = "";
      await renderRunning();
      toast("共享服务已启动");
    } catch (e) {
      errEl.textContent = String(e);
      errEl.classList.add("show");
    }
  };
}

/* ---------- 渲染：运行管理视图 ---------- */
async function renderRunning() {
  const st = state.status!;
  $("#app").innerHTML = `
    ${renderBg()}
    <div class="wrap view wrap-running">
      <div class="hero glass">
        <div class="logo">${ICONS.share}</div>
        <div class="htxt">
          <h1>局域网文件分享</h1>
          <p class="sub">同一网络下的设备可通过浏览器访问和下载共享文件</p>
        </div>
        <div class="status-pill"><span class="dot on"></span>运行中 · :${st.port}</div>
        <button class="btn btn-icon" id="settingsBtn" title="共享设置">${ICONS.gear}</button>
        <button class="btn btn-danger" id="stopBtn">停止服务</button>
      </div>

      <div class="glass addr-card">
        <div class="addr-main">
          <div class="addr-label">其他设备访问地址</div>
          <div class="ip-tabs" id="ipTabs"></div>
          <div class="addr-url" id="addrUrl"></div>
          <div class="addr-actions">
            <button class="btn btn-primary" id="copyBtn">${ICONS.copy}复制地址</button>
            <button class="btn" id="openBtn">${ICONS.browser}在浏览器打开</button>
          </div>
        </div>
        <div class="qr-box"><img id="qrImg" alt="访问二维码"></div>
      </div>

      <div class="glass panel">
        <div class="toolbar">
          <button class="btn btn-primary" id="addFilesBtn">${ICONS.addFile}添加文件</button>
          <button class="btn" id="addFolderBtn">${ICONS.addFolder}添加文件夹</button>
          <button class="btn" id="refreshBtn">${ICONS.refresh}刷新</button>
          <span class="spacer"></span>
          <span class="count" id="count"></span>
          <button class="btn btn-danger" id="clearBtn">清空</button>
        </div>
        <div class="dropzone" id="dropzone">
          ${ICONS.upload}
          <div class="t">拖拽文件到此处上传</div>
          <div class="d">或点击上方按钮选择文件 / 文件夹（复制到共享目录，原文件保留）</div>
        </div>
        <div class="crumb" id="crumb"></div>
        <div class="table-card glass-strong">
          <table>
            <thead><tr><th>名称</th><th class="col-size">大小</th><th class="col-time">修改时间</th><th class="col-act"></th></tr></thead>
            <tbody id="tbody"></tbody>
          </table>
        </div>
      </div>
      <footer class="app-footer">
        <button class="github-link" id="githubBtn">${ICONS.github}<span>GitHub · ztoooooo/LocalShare</span></button>
      </footer>
    </div>

    <!-- 共享设置弹窗：访问令牌 / 访客上传 -->
    <div class="modal-mask" id="settingsMask">
      <div class="modal glass-strong settings-modal">
        <h3>共享设置</h3>
        <div class="switch-row">
          <div class="switch-info">
            <div class="t">访问令牌（加密访问）</div>
            <div class="d">开启后访问地址须携带 access 令牌，由服务端强制校验</div>
          </div>
          <label class="switch"><input id="authToggle" type="checkbox" ${st.authEnabled ? "checked" : ""}><span class="slider"></span></label>
        </div>
        <div class="switch-row">
          <div class="switch-info">
            <div class="t">允许访客上传</div>
            <div class="d">开启后浏览器端访客可向共享目录上传文件，默认关闭</div>
          </div>
          <label class="switch"><input id="uploadToggle" type="checkbox" ${st.uploadEnabled ? "checked" : ""}><span class="slider"></span></label>
        </div>
        <div class="token-row" id="tokenRow" style="${st.authEnabled ? "" : "display:none"}">
          <div class="token-val" id="tokenVal">${st.token}</div>
          <button class="btn" id="refreshTokenBtn">${ICONS.refresh}刷新令牌</button>
        </div>
        <div class="modal-actions">
          <button class="btn btn-primary" id="settingsClose">完成</button>
        </div>
      </div>
    </div>

    <div class="modal-mask" id="modalMask">
      <div class="modal glass-strong">
        <h3 id="modalTitle">确认操作</h3>
        <p id="modalText"></p>
        <div class="modal-actions">
          <button class="btn" id="modalCancel">取消</button>
          <button class="btn btn-danger" id="modalOk">确认</button>
        </div>
      </div>
    </div>
    <div class="toast" id="toast"></div>
  `;

  bindRunningEvents();
  await refreshAddr();
  await loadEntries();
}

function bindRunningEvents() {
  $("#stopBtn").onclick = async () => {
    await StopServer();
    state.running = false;
    state.status = null;
    await renderSetup();
    toast("服务已停止");
  };
  $("#copyBtn").onclick = async () => {
    await navigator.clipboard.writeText(currentURL());
    toast("地址已复制到剪贴板");
  };
  $("#openBtn").onclick = async () => {
    await OpenInBrowser(currentURL());
  };

  // 共享设置弹窗
  const settingsMask = $("#settingsMask");
  $("#settingsBtn").onclick = () => settingsMask.classList.add("show");
  $("#settingsClose").onclick = () => settingsMask.classList.remove("show");
  settingsMask.onclick = (e) => { if (e.target === settingsMask) settingsMask.classList.remove("show"); };
  $("#githubBtn").onclick = () => OpenInBrowser(GITHUB_URL);
  $("#authToggle").onclick = async (e) => {
    const v = (e.target as HTMLInputElement).checked;
    state.status = await SetAuthEnabled(v);
    $("#tokenRow").setAttribute("style", v ? "" : "display:none");
    await refreshAddr();
    toast(v ? "访问令牌已开启" : "访问令牌已关闭");
  };
  $("#uploadToggle").onclick = async (e) => {
    const v = (e.target as HTMLInputElement).checked;
    state.status = await SetUploadEnabled(v);
    toast(v ? "已允许访客上传" : "已关闭访客上传");
  };
  $("#refreshTokenBtn").onclick = async () => {
    state.status = await RefreshToken();
    $("#tokenVal").textContent = state.status.token;
    await refreshAddr();
    toast("令牌已刷新，旧令牌立即失效");
  };
  $("#addFilesBtn").onclick = async () => {
    const files = await PickFiles();
    if (!files || !files.length) return;
    await AddFiles(files, state.cwd);
    toast(`已添加 ${files.length} 个文件`);
    await loadEntries();
  };
  $("#addFolderBtn").onclick = async () => {
    const name = await AddFolder("", state.cwd);
    if (name) { toast(`文件夹「${name}」已添加`); await loadEntries(); }
  };
  $("#refreshBtn").onclick = () => loadEntries();
  $("#clearBtn").onclick = () =>
    confirmModal("清空共享目录", "将删除共享目录内的全部文件和文件夹，此操作不可撤销。确认清空？", async () => {
      await ClearAll();
      state.cwd = "";
      toast("共享目录已清空");
      await loadEntries();
    });

  // 拖拽上传：使用 Wails 原生 OnFileDrop，直接拿到操作系统的绝对路径
  const dz = $("#dropzone");
  dz.onclick = () => ($("#addFilesBtn") as HTMLButtonElement).click();
  OnFileDrop(async (_x: number, _y: number, paths: string[]) => {
    if (!paths || !paths.length) return;
    try {
      // AddFiles 内部对文件与目录均适用（目录递归复制）
      await AddFiles(paths, state.cwd);
      toast(`已添加 ${paths.length} 个项目`);
      await loadEntries();
    } catch (e) {
      toast(String(e), true);
    }
  }, true);
}

async function refreshAddr() {
  const st = state.status!;
  // IP 切换
  const tabs = $("#ipTabs");
  tabs.innerHTML = st.ips.map((ip) => `<button class="ip-tab ${ip === state.currentIP ? "active" : ""}" data-ip="${ip}">${ip}</button>`).join("");
  tabs.querySelectorAll<HTMLElement>(".ip-tab").forEach((b) => {
    b.onclick = async () => { state.currentIP = b.dataset.ip!; await refreshAddr(); };
  });
  if (!st.ips.includes(state.currentIP)) state.currentIP = st.ips[0] ?? "";
  $("#addrUrl").textContent = currentURL();
  const dataUrl = await QRCode(currentURL());
  ($("#qrImg") as HTMLImageElement).src = dataUrl;
}

function crumbParts(): string[] {
  return state.cwd ? state.cwd.split("/").filter(Boolean) : [];
}

async function loadEntries() {
  state.entries = await ListEntries(state.cwd);
  // 面包屑
  const parts = crumbParts();
  const crumb = $("#crumb");
  let acc = "";
  crumb.innerHTML =
    `<button data-path="">共享根目录</button>` +
    parts.map((p) => {
      acc += (acc ? "/" : "") + p;
      return `<span class="sep">/</span><button data-path="${acc}">${p}</button>`;
    }).join("") +
    (parts.length ? `<span class="sep"></span><span class="cur"></span>` : "");
  crumb.querySelectorAll<HTMLElement>("button").forEach((b) => {
    b.onclick = async () => { state.cwd = b.dataset.path ?? ""; await loadEntries(); };
  });

  $("#count").textContent = `${state.entries.length} 个项目`;
  const tbody = $("#tbody");
  if (!state.entries.length) {
    tbody.innerHTML = `<tr class="empty-row"><td colspan="4">该目录为空，可通过上方按钮或拖拽添加文件</td></tr>`;
    return;
  }
  tbody.innerHTML = state.entries.map((en) => {
    const icon = en.isDir ? ICONS.folder : ICONS.file;
    const nameCell = en.isDir
      ? `<a data-dir="${en.path}">${en.name}</a>`
      : `<span class="n">${en.name}</span>`;
    return `<tr>
      <td><div class="name-cell">${icon}${nameCell}</div></td>
      <td class="col-size">${en.isDir ? "-" : fmtSize(en.size)}</td>
      <td class="col-time">${fmtTime(en.modTime as unknown as string)}</td>
      <td class="col-act"><button class="icon-del" data-del="${en.path}" title="删除">${ICONS.trash}</button></td>
    </tr>`;
  }).join("");

  tbody.querySelectorAll<HTMLElement>("[data-dir]").forEach((a) => {
    a.onclick = async () => { state.cwd = a.dataset.dir!; await loadEntries(); };
  });
  tbody.querySelectorAll<HTMLElement>("[data-del]").forEach((b) => {
    b.onclick = () => confirmModal("删除确认", `确认删除「${b.dataset.del}」？文件夹将连同其内容一并删除。`, async () => {
      await DeleteEntry(b.dataset.del!);
      toast("已删除");
      await loadEntries();
    });
  });
}

/* ---------- 确认弹窗 ---------- */
function confirmModal(title: string, text: string, onOk: () => Promise<void>) {
  $("#modalTitle").textContent = title;
  $("#modalText").textContent = text;
  $("#modalMask").classList.add("show");
  $("#modalCancel").onclick = () => $("#modalMask").classList.remove("show");
  $("#modalOk").onclick = async () => {
    $("#modalMask").classList.remove("show");
    await onOk();
  };
}

/* ---------- 启动 ---------- */
async function bootstrap() {
  try {
    const st = await GetStatus();
    if (st.running) {
      state.running = true;
      state.status = st;
      state.currentIP = st.ips[0] ?? "";
      await renderRunning();
    } else {
      await renderSetup();
    }
  } catch (e) {
    document.body.innerHTML = `<div style="padding:40px;font-family:sans-serif">初始化失败：${String(e)}</div>`;
  }
}

bootstrap();
