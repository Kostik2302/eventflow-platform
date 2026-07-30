const formatNumber = new Intl.NumberFormat("en-US");
const escapeHTML = value => String(value ?? "").replace(/[&<>"']/g, char => ({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"}[char]));

async function getJSON(path) {
  const response = await fetch(path);
  if (!response.ok) throw new Error(`${response.status} ${response.statusText}`);
  return response.json();
}

function renderSummary(data) {
  document.querySelector("#total").textContent = formatNumber.format(data.total_events);
  document.querySelector("#users").textContent = formatNumber.format(data.unique_users);
  document.querySelector("#rate").textContent = (data.total_events / 24).toFixed(1);
  renderTypes(data.event_types || []);
  renderChart(data.timeline || []);
}

function renderTypes(items) {
  const root = document.querySelector("#types");
  if (!items.length) return;
  const max = Math.max(...items.map(item => item.count));
  root.innerHTML = items.slice(0, 7).map(item => `
    <div class="type-row">
      <div class="type-info"><span>${escapeHTML(item.type)}</span><span>${formatNumber.format(item.count)}</span></div>
      <div class="bar"><i style="width:${Math.max(3, item.count / max * 100)}%"></i></div>
    </div>`).join("");
}

function renderChart(items) {
  const root = document.querySelector("#chart");
  if (!items.length) return;
  const width = 900;
  const height = 230;
  const padding = 8;
  const max = Math.max(...items.map(item => item.count), 1);
  const points = items.map((item, index) => {
    const x = padding + index * ((width - padding * 2) / Math.max(items.length - 1, 1));
    const y = height - padding - (item.count / max) * (height - padding * 2);
    return {x, y, count: item.count};
  });
  const line = points.map(point => `${point.x},${point.y}`).join(" ");
  const area = `${padding},${height} ${line} ${width - padding},${height}`;
  root.innerHTML = `<svg viewBox="0 0 ${width} ${height}" preserveAspectRatio="none">
    <defs><linearGradient id="areaFill" x1="0" x2="0" y1="0" y2="1"><stop offset="0" stop-color="#91f2c1" stop-opacity=".22"/><stop offset="1" stop-color="#91f2c1" stop-opacity="0"/></linearGradient></defs>
    <line class="axis" x1="0" y1="${height*.25}" x2="${width}" y2="${height*.25}"/>
    <line class="axis" x1="0" y1="${height*.5}" x2="${width}" y2="${height*.5}"/>
    <line class="axis" x1="0" y1="${height*.75}" x2="${width}" y2="${height*.75}"/>
    <polygon class="area" points="${area}"/>
    <polyline class="line" points="${line}"/>
    ${points.map(point => `<circle class="point" cx="${point.x}" cy="${point.y}" r="3"><title>${point.count} events</title></circle>`).join("")}
  </svg>`;
}

function renderEvents(data) {
  const root = document.querySelector("#events");
  if (!data.events?.length) return;
  root.innerHTML = data.events.map(event => `
    <tr>
      <td><span class="event-name">${escapeHTML(event.type)}</span></td>
      <td>${escapeHTML(event.user_id)}</td>
      <td><span class="tag">${escapeHTML(event.source || "unknown")}</span></td>
      <td title="${escapeHTML(JSON.stringify(event.properties || {}))}">${escapeHTML(JSON.stringify(event.properties || {}))}</td>
      <td>${new Date(event.occurred_at).toLocaleString()}</td>
    </tr>`).join("");
}

async function refresh() {
  const button = document.querySelector("#refresh");
  button.disabled = true;
  button.textContent = "Loading…";
  try {
    const [summary, events] = await Promise.all([
      getJSON("/api/v1/analytics/summary"),
      getJSON("/api/v1/events/recent?limit=12")
    ]);
    renderSummary(summary);
    renderEvents(events);
  } finally {
    button.disabled = false;
    button.textContent = "Refresh data";
  }
}

document.querySelector("#refresh").addEventListener("click", refresh);
refresh().catch(console.error);
setInterval(() => refresh().catch(console.error), 15000);
