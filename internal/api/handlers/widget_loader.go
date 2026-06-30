package handlers

import "net/http"

const widgetLoaderJS = `(function(){var s=document.currentScript;if(!s)return;var w=s.dataset.widgetId||"",u=s.dataset.apiUrl||"",a=s.dataset.appUrl||"http://localhost:3001",f=document.createElement("iframe");f.src=a.replace(/\/$/,"")+"/widget?widget_id="+encodeURIComponent(w)+"&api="+encodeURIComponent(u);f.style.cssText="position:fixed;bottom:16px;right:16px;width:380px;height:480px;border:none;border-radius:12px;box-shadow:0 4px 24px rgba(0,0,0,.15);z-index:99999";f.title="erp-chat";document.body.appendChild(f);window.addEventListener("message",function(e){if(e.data&&e.data.type==="erpchat-page-context-request"){f.contentWindow&&f.contentWindow.postMessage({type:"erpchat-page-context",pageContext:{url:location.href,title:document.title,selection:(window.getSelection()||"").toString()}}, "*")}});})();`

func ServeWidgetLoader(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	_, _ = w.Write([]byte(widgetLoaderJS))
}
