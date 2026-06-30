(function () {
  const script = document.currentScript as HTMLScriptElement | null
  if (!script) return
  const widgetId = script.dataset.widgetId || ''
  const apiUrl = script.dataset.apiUrl || ''
  const appUrl = script.dataset.appUrl || 'http://localhost:3001'
  const iframe = document.createElement('iframe')
  iframe.src = `${appUrl.replace(/\/$/, '')}/widget?widget_id=${encodeURIComponent(widgetId)}&api=${encodeURIComponent(apiUrl)}`
  iframe.style.cssText = 'position:fixed;bottom:16px;right:16px;width:380px;height:480px;border:none;border-radius:12px;box-shadow:0 4px 24px rgba(0,0,0,.15);z-index:99999'
  iframe.title = 'erp-chat'
  document.body.appendChild(iframe)

  window.addEventListener('message', (ev) => {
    if (ev.data?.type === 'erpchat-page-context-request') {
      iframe.contentWindow?.postMessage({
        type: 'erpchat-page-context',
        pageContext: {
          url: location.href,
          title: document.title,
          selection: window.getSelection()?.toString() || '',
        },
      }, '*')
    }
  })
})()

export {}
