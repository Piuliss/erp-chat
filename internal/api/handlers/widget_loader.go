package handlers

import "net/http"

const widgetLoaderJS = `(function(){
var s=document.currentScript;if(!s)return;
var w=s.dataset.widgetId||"",u=s.dataset.apiUrl||"",a=s.dataset.appUrl||"http://localhost:3001";
var collapsed=false,frame=null,btn=null;
function extractEntities(selectors){
  var out={};if(!selectors)return out;
  try{Object.keys(selectors).forEach(function(k){
    var el=document.querySelector(selectors[k]);if(el)out[k]=(el.textContent||"").trim();
  });}catch(e){}
  return out;
}
function pageCtx(extra){
  return{url:location.href,title:document.title,selection:(window.getSelection()||"").toString(),entities:extra||{}};
}
function mount(cfg){
  btn=document.createElement("button");
  btn.textContent="Chat";
  btn.style.cssText="position:fixed;bottom:16px;right:16px;z-index:99998;padding:12px 16px;border:none;border-radius:999px;color:#fff;cursor:pointer;box-shadow:0 4px 16px rgba(0,0,0,.2);background:"+(cfg.theme&&cfg.theme.primary||"#2563eb");
  frame=document.createElement("iframe");
  frame.style.cssText="position:fixed;bottom:72px;right:16px;width:380px;height:480px;border:none;border-radius:12px;box-shadow:0 4px 24px rgba(0,0,0,.15);z-index:99999;display:none";
  frame.title="erp-chat";
  frame.src=a.replace(/\/$/,"")+"/widget?widget_id="+encodeURIComponent(w)+"&api="+encodeURIComponent(u);
  btn.onclick=function(){collapsed=!collapsed;frame.style.display=collapsed?"block":"none";};
  document.body.appendChild(btn);document.body.appendChild(frame);
  window.addEventListener("message",function(e){
    if(e.data&&e.data.type==="erpchat-page-context-request"){
      var sel=(cfg.context_extractors&&cfg.context_extractors.selectors)||{};
      frame.contentWindow&&frame.contentWindow.postMessage({type:"erpchat-page-context",pageContext:pageCtx(extractEntities(sel)),erpContext:window.__erpContext||null},"*");
    }
    if(e.data&&e.data.type==="erpchat-erp-context"&&window.__erpContext){
      frame.contentWindow&&frame.contentWindow.postMessage({type:"erpchat-page-context",pageContext:pageCtx(extractEntities((cfg.context_extractors&&cfg.context_extractors.selectors)||{})),erpContext:window.__erpContext},"*");
    }
  });
}
if(w&&u){fetch(u.replace(/\/$/,"")+"/api/v1/widget/config?widget_id="+encodeURIComponent(w)).then(function(r){return r.json()}).then(mount).catch(function(){mount({theme:{primary:"#2563eb"}});});}
})();`

func ServeWidgetLoader(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	_, _ = w.Write([]byte(widgetLoaderJS))
}
