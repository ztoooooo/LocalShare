package server

import (
	"io"
	"net/http"
)

// serveTokenGate 输出令牌输入页；提交后携带 ?access= 重新进入
func serveTokenGate(w io.Writer, r *http.Request) error {
	_, err := io.WriteString(w, tokenGateHTML)
	return err
}

const tokenGateHTML = `<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover">
<title>LocalShare · 访问验证</title>
<style>
  *{box-sizing:border-box;margin:0;padding:0}
  body{min-height:100vh;display:grid;place-items:center;font-family:-apple-system,BlinkMacSystemFont,"PingFang SC","Microsoft YaHei",system-ui,sans-serif;color:#1d1d1f;
    background:radial-gradient(1000px 700px at 15% 5%,#ffd6e8 0,transparent 60%),radial-gradient(900px 700px at 90% 0,#bcd9ff 0,transparent 55%),radial-gradient(900px 800px at 50% 110%,#d8c8ff 0,transparent 60%),#eef1f7;padding:24px}
  .card{width:min(420px,100%);padding:34px 30px;border-radius:26px;background:rgba(255,255,255,.55);
    backdrop-filter:blur(30px) saturate(180%);-webkit-backdrop-filter:blur(30px) saturate(180%);
    border:1px solid rgba(255,255,255,.65);box-shadow:0 24px 60px rgba(31,38,135,.16),inset 0 1px 0 rgba(255,255,255,.7)}
  .logo{width:58px;height:58px;border-radius:18px;margin:0 auto 18px;display:grid;place-items:center;
    background:linear-gradient(145deg,#0a84ff,#5e5ce6 55%,#ff375f);box-shadow:0 10px 24px rgba(10,132,255,.35),inset 0 1px 0 rgba(255,255,255,.5)}
  .logo svg{width:30px;height:30px;fill:#fff}
  h1{font-size:21px;text-align:center;font-weight:700;letter-spacing:-.3px}
  p{margin:8px 0 22px;text-align:center;color:#6e6e73;font-size:13.5px}
  input{width:100%;padding:13px 16px;border-radius:15px;border:1px solid rgba(255,255,255,.65);background:rgba(255,255,255,.5);
    font-size:14px;outline:none;transition:.2s;box-shadow:inset 0 1px 2px rgba(0,0,0,.04)}
  input:focus{border-color:#0a84ff;background:rgba(255,255,255,.8);box-shadow:0 0 0 4px rgba(10,132,255,.15)}
  button{width:100%;margin-top:14px;padding:13px;border:0;border-radius:15px;font-size:15px;font-weight:600;color:#fff;cursor:pointer;
    background:linear-gradient(145deg,#0a84ff,#5e5ce6);box-shadow:0 10px 22px rgba(10,132,255,.35);transition:transform .18s,box-shadow .18s}
  button:hover{transform:translateY(-1px);box-shadow:0 14px 28px rgba(10,132,255,.42)}
  button:active{transform:scale(.98)}
  .err{display:none;margin-top:12px;font-size:13px;color:#ff3b30;text-align:center}
</style>
</head>
<body>
  <form class="card" id="f">
    <div class="logo"><svg viewBox="0 0 24 24"><path d="M12 2a5 5 0 0 0-5 5v3H6a2 2 0 0 0-2 2v8a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-8a2 2 0 0 0-2-2h-1V7a5 5 0 0 0-5-5zm-3 8V7a3 3 0 1 1 6 0v3H9z"/></svg></div>
    <h1>LocalShare 访问验证</h1>
    <p>该共享已启用访问令牌，请输入令牌后继续</p>
    <input id="token" type="password" placeholder="访问令牌 access token" autocomplete="off" required>
    <button type="submit">进入共享</button>
    <div class="err" id="err">令牌不能为空</div>
  </form>
<script>
  document.getElementById('f').addEventListener('submit', function(e){
    e.preventDefault();
    var t = document.getElementById('token').value.trim();
    if(!t){ document.getElementById('err').style.display='block'; return; }
    var url = new URL(window.location.href);
    url.searchParams.set('access', t);
    url.hash = '';
    window.location.href = url.toString();
  });
</script>
</body>
</html>`
