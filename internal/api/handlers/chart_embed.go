package handlers

import "net/http"

const chartEmbedJS = `(function(){
var s=document.currentScript;if(!s)return;
var chartId=s.dataset.chartId||"",api=s.dataset.apiUrl||"";
if(!chartId||!api)return;
var el=document.createElement("div");
el.style.cssText="font-family:system-ui,sans-serif;padding:12px;background:#fff;border-radius:8px;box-shadow:0 1px 4px rgba(0,0,0,.1)";
s.parentNode.insertBefore(el,s);
fetch(api.replace(/\/$/,"")+"/api/v1/saved-charts/"+encodeURIComponent(chartId)+"/embed")
  .then(function(r){return r.json()})
  .then(function(cfg){
    el.innerHTML="<h3 style=\"margin:0 0 8px;font-size:1rem\">"+(cfg.title||"Chart")+"</h3>";
    var data=cfg.data||{};
    var cols=data.columns||[];
    var rows=data.rows||[];
    if(!cols.length||!rows.length){el.innerHTML+="<p>Sin datos</p>";return;}
    var table="<table style=\"width:100%;border-collapse:collapse;font-size:.85rem\"><thead><tr>";
    cols.forEach(function(c){table+="<th align=\"left\" style=\"border-bottom:1px solid #e2e8f0;padding:4px\">"+c+"</th>";});
    table+="</tr></thead><tbody>";
    rows.slice(0,50).forEach(function(row){
      table+="<tr>";
      row.forEach(function(cell){table+="<td style=\"padding:4px;border-bottom:1px solid #f1f5f9\">"+cell+"</td>";});
      table+="</tr>";
    });
    table+="</tbody></table>";
    el.innerHTML+=table;
  })
  .catch(function(){el.innerHTML="<p>Error cargando gráfico</p>";});
})();`

func ServeChartEmbed(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=300")
	_, _ = w.Write([]byte(chartEmbedJS))
}
