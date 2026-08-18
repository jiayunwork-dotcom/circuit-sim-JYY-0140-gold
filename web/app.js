const $ = (id) => document.getElementById(id);

const COLORS = ["#2f6feb", "#e05d2a", "#1e9e6a", "#8b4fd6", "#c2a020", "#3a8fa8"];

let currentData = "";

async function fetchText(url) {
  const res = await fetch(url);
  if (!res.ok) throw new Error("load " + url + " failed: " + res.status);
  return res.text();
}

async function loadExample() {
  const name = $("example").value;
  const text = await fetchText("/example/" + name);
  $("netlist").value = text;
  currentData = text;
  $("error").classList.add("hidden");
}

async function loadMeta() {
  const res = await fetch("/api/meta");
  if (!res.ok) return;
  const meta = await res.json();
  if (!meta.examples || meta.examples.length === 0) return;
  const sel = $("example");
  sel.innerHTML = "";
  for (const name of meta.examples) {
    const opt = document.createElement("option");
    opt.value = name;
    opt.textContent = name;
    sel.appendChild(opt);
  }
}

function showError(message) {
  $("error").textContent = message;
  $("error").classList.remove("hidden");
}

function renderTable(rows) {
  if (rows.length === 0) return "<p>（无数据）</p>";
  let html = "<table><tr><th>项目</th><th>值</th></tr>";
  for (const r of rows) {
    html += "<tr><td>" + r[0] + "</td><td>" + r[1] + "</td></tr>";
  }
  return html + "</table>";
}

function drawSeries(t, series, labels) {
  const canvas = $("curve");
  if (!canvas) return;
  const ctx = canvas.getContext("2d");
  const dpr = window.devicePixelRatio || 1;
  const w = canvas.clientWidth;
  const h = 280;
  canvas.width = w * dpr;
  canvas.height = h * dpr;
  ctx.scale(dpr, dpr);
  ctx.clearRect(0, 0, w, h);

  let vmin = Infinity, vmax = -Infinity;
  for (const vals of series) {
    for (const v of vals) {
      if (v < vmin) vmin = v;
      if (v > vmax) vmax = v;
    }
  }
  if (vmin === vmax) { vmin -= 1; vmax += 1; }
  const pad = 12;
  const tmin = t[0], tmax = t[t.length - 1];
  const tx = (x) => pad + ((x - tmin) / (tmax - tmin || 1)) * (w - 2 * pad);
  const ty = (y) => h - pad - ((y - vmin) / (vmax - vmin)) * (h - 2 * pad);

  ctx.strokeStyle = "#c9ced8";
  ctx.lineWidth = 1;
  ctx.beginPath();
  ctx.moveTo(pad, pad);
  ctx.lineTo(pad, h - pad);
  ctx.lineTo(w - pad, h - pad);
  ctx.stroke();

  ctx.font = "11px sans-serif";
  ctx.fillStyle = "#555";
  ctx.fillText(vmax.toExponential(3), 2, pad + 4);
  ctx.fillText(vmin.toExponential(3), 2, h - pad - 2);

  series.forEach((vals, si) => {
    ctx.strokeStyle = COLORS[si % COLORS.length];
    ctx.lineWidth = 2;
    ctx.beginPath();
    for (let i = 0; i < t.length; i++) {
      const x = tx(t[i]);
      const y = ty(vals[i]);
      if (i === 0) ctx.moveTo(x, y);
      else ctx.lineTo(x, y);
    }
    ctx.stroke();
  });

  $("legend").innerHTML = labels
    .map((l, i) => '<span style="color:' + COLORS[i % COLORS.length] + '">■ ' + l + "</span>")
    .join(" ");
}

async function solve() {
  $("error").classList.add("hidden");
  const mode = $("mode").value;
  const nl = $("netlist").value.trim();
  if (!nl) { showError("网表为空"); return; }
  try {
    if (mode === "dc") {
      const res = await fetch("/api/dc", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: nl,
      });
      const data = await res.json();
      if (!res.ok) { showError("[" + data.code + "] " + data.message); return; }
      const rows = [];
      const nodes = Object.keys(data.NodeVoltages || {}).sort();
      for (const n of nodes) rows.push(["V(" + n + ")", data.NodeVoltages[n].toExponential(6) + " V"]);
      for (const name of Object.keys(data.SourceCurrents || {}).sort()) {
        rows.push(["I(" + name + ")", data.SourceCurrents[name].toExponential(6) + " A"]);
      }
      $("result-title").textContent = "直流工作点（迭代 " + data.Iterations + " 次）";
      $("result").innerHTML = renderTable(rows);
      if ($("curve")) $("curve").remove();
      if ($("legend")) $("legend").remove();
    } else {
      const payload = {
        netlist: nl,
        dt: parseFloat($("dt").value),
        tstop: parseFloat($("tstop").value),
      };
      const res = await fetch("/api/tran", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(payload),
      });
      const data = await res.json();
      if (!res.ok) { showError("[" + data.code + "] " + data.message); return; }
      $("result-title").textContent = "瞬态（" + data.T.length + " 个采样点）";
      $("result").innerHTML = "";
      let canvas = $("curve");
      if (!canvas) {
        canvas = document.createElement("canvas");
        canvas.id = "curve";
        $("result").appendChild(canvas);
        const legend = document.createElement("div");
        legend.className = "legend";
        legend.id = "legend";
        $("result").appendChild(legend);
      }
      drawSeries(data.T, data.Values, data.Nodes);
    }
  } catch (e) {
    showError("请求失败: " + e.message);
  }
}

$("load").addEventListener("click", loadExample);
$("solve").addEventListener("click", solve);

(async function init() {
  try {
    await loadMeta();
    await loadExample();
    const presets = {
      "rc.json": { dt: "0.001", tstop: "1.5" },
      "diode.json": { dt: "0.001", tstop: "0.01" },
      "dc_divider.json": { dt: "0.001", tstop: "1.5" },
    };
    $("example").addEventListener("change", () => {
      const p = presets[$("example").value];
      if (p) { $("dt").value = p.dt; $("tstop").value = p.tstop; }
    });
  } catch (e) {
    showError(e.message);
  }
})();
