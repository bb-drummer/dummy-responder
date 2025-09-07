package handlers

import (
	"fmt"
	"net/http"

	"gitlab.bjoernbartels.earth/devops/dummy-responder/internal/types"
)

// HandleTestPage godoc
//
//	@Summary		Interactive test page
//	@Description	Serves an HTML page for testing WebSocket and SSE functionality
//	@Tags			Testing
//	@Accept			json
//	@Produce		html
//	@Success		200	{string}	string	"HTML test page"
//	@Router			/test [get]
func HandleTestPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set(types.HeaderContentType, types.ContentTypeHTML)

	html := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>🤖 Dummy Responder - Test Page</title>
    <style>
        body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; max-width: 1200px; margin: 0 auto; padding: 20px; background: #f5f5f5; }
        .container { display: grid; grid-template-columns: 1fr 1fr; gap: 20px; margin-top: 20px; }
        .panel { background: white; border-radius: 8px; padding: 20px; box-shadow: 0 2px 4px rgba(0,0,0,0.1); }
        .output { height: 300px; overflow-y: auto; border: 1px solid #ddd; padding: 10px; background: #f9f9f9; font-family: monospace; font-size: 12px; }
        .controls { margin-bottom: 15px; }
        .controls input, .controls button { margin: 5px; padding: 8px 12px; border: 1px solid #ddd; border-radius: 4px; }
        .controls button { background: #007bff; color: white; border: none; cursor: pointer; }
        .controls button:hover { background: #0056b3; }
        .controls button:disabled { background: #6c757d; cursor: not-allowed; }
        .status { padding: 8px; border-radius: 4px; margin: 10px 0; font-weight: bold; }
        .status.connected { background: #d4edda; color: #155724; }
        .status.disconnected { background: #f8d7da; color: #721c24; }
        .status.connecting { background: #fff3cd; color: #856404; }
    </style>
</head>
<body>
    <h1>🤖 Dummy Responder - Real-time Testing</h1>
    <p>Test WebSocket and Server-Sent Events functionality.</p>
    
    <div class="container">
        <div class="panel">
            <h2>🌐 WebSocket Test</h2>
            <div class="controls">
                <input type="text" id="wsMessage" placeholder="Message" value="Hello WebSocket">
                <input type="text" id="wsInterval" placeholder="Interval" value="2s">
                <button id="wsConnect">Connect</button>
                <button id="wsDisconnect" disabled>Disconnect</button>
            </div>
            <div id="wsStatus" class="status disconnected">Disconnected</div>
            <div id="wsOutput" class="output"></div>
        </div>
        
        <div class="panel">
            <h2>📡 Server-Sent Events Test</h2>
            <div class="controls">
                <input type="text" id="sseMessage" placeholder="Message" value="Hello SSE">
                <input type="text" id="sseInterval" placeholder="Interval" value="1s">
                <button id="sseConnect">Connect</button>
                <button id="sseDisconnect" disabled>Disconnect</button>
            </div>
            <div id="sseStatus" class="status disconnected">Disconnected</div>
            <div id="sseOutput" class="output"></div>
        </div>
    </div>

    <script>
        let ws = null, eventSource = null;

        document.getElementById('wsConnect').addEventListener('click', () => {
            const message = document.getElementById('wsMessage').value;
            const interval = document.getElementById('wsInterval').value;
            const wsUrl = ` + "`${window.location.protocol === 'https:' ? 'wss:' : 'ws:'}//${window.location.host}/ws?message=${encodeURIComponent(message)}&wsInterval=${encodeURIComponent(interval)}`" + `;

            document.getElementById('wsStatus').textContent = 'Connecting...';
            document.getElementById('wsStatus').className = 'status connecting';
            
            ws = new WebSocket(wsUrl);
            ws.onopen = () => {
                document.getElementById('wsStatus').textContent = 'Connected';
                document.getElementById('wsStatus').className = 'status connected';
                document.getElementById('wsConnect').disabled = true;
                document.getElementById('wsDisconnect').disabled = false;
            };
            ws.onmessage = (event) => {
                const data = JSON.parse(event.data);
                document.getElementById('wsOutput').innerHTML += ` + "`<div>[${new Date().toLocaleTimeString()}] ${JSON.stringify(data)}</div>`" + `;
            };
            ws.onclose = () => {
                document.getElementById('wsStatus').textContent = 'Disconnected';
                document.getElementById('wsStatus').className = 'status disconnected';
                document.getElementById('wsConnect').disabled = false;
                document.getElementById('wsDisconnect').disabled = true;
            };
        });

        document.getElementById('wsDisconnect').addEventListener('click', () => {
            if (ws) ws.close();
        });

        document.getElementById('sseConnect').addEventListener('click', () => {
            const message = document.getElementById('sseMessage').value;
            const interval = document.getElementById('sseInterval').value;
            const sseUrl = ` + "`${window.location.protocol}//${window.location.host}/sse?message=${encodeURIComponent(message)}&sseInterval=${encodeURIComponent(interval)}`" + `;

            document.getElementById('sseStatus').textContent = 'Connecting...';
            document.getElementById('sseStatus').className = 'status connecting';
            
            eventSource = new EventSource(sseUrl);
            eventSource.onopen = () => {
                document.getElementById('sseStatus').textContent = 'Connected';
                document.getElementById('sseStatus').className = 'status connected';
                document.getElementById('sseConnect').disabled = true;
                document.getElementById('sseDisconnect').disabled = false;
            };
            eventSource.onmessage = (event) => {
                const data = JSON.parse(event.data);
                document.getElementById('sseOutput').innerHTML += ` + "`<div>[${new Date().toLocaleTimeString()}] ${JSON.stringify(data)}</div>`" + `;
            };
            eventSource.onerror = () => {
                document.getElementById('sseStatus').textContent = 'Error';
                document.getElementById('sseStatus').className = 'status disconnected';
                document.getElementById('sseConnect').disabled = false;
                document.getElementById('sseDisconnect').disabled = true;
            };
        });

        document.getElementById('sseDisconnect').addEventListener('click', () => {
            if (eventSource) {
                eventSource.close();
                document.getElementById('sseStatus').textContent = 'Disconnected';
                document.getElementById('sseStatus').className = 'status disconnected';
                document.getElementById('sseConnect').disabled = false;
                document.getElementById('sseDisconnect').disabled = true;
            }
        });
    </script>
</body>
</html>`

	fmt.Fprint(w, html)
}
