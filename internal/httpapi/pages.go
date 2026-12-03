package httpapi

import "net/http"

func (h *Handler) HomePage(w http.ResponseWriter, r *http.Request) {
	writeHTML(w, homeHTML)
}

func (h *Handler) DirectPage(w http.ResponseWriter, r *http.Request) {
	writeHTML(w, directHTML)
}

func (h *Handler) GroupPage(w http.ResponseWriter, r *http.Request) {
	writeHTML(w, groupHTML)
}

func (h *Handler) ChatPage(w http.ResponseWriter, r *http.Request) {
	writeHTML(w, chatHTML)
}

func writeHTML(w http.ResponseWriter, html string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(html))
}

const pageCSS = `
body{font-family:Inter,system-ui,Arial,sans-serif;margin:0;background:#f7f7f4;color:#202124}
main{max-width:880px;margin:0 auto;padding:32px}
a{color:#0b57d0}
.panel{background:#fff;border:1px solid #ddd;border-radius:8px;padding:20px;margin:16px 0}
label{display:block;font-weight:700;margin-top:12px}
input{width:100%;box-sizing:border-box;padding:12px;border:1px solid #bbb;border-radius:6px;margin-top:6px}
button{margin-top:16px;padding:12px 16px;border:0;border-radius:6px;background:#0b57d0;color:white;font-weight:700;cursor:pointer}
pre{white-space:pre-wrap;background:#111;color:#f8f8f2;padding:16px;border-radius:8px}
#messages{height:420px;overflow:auto;background:#fff;border:1px solid #ddd;border-radius:8px;padding:12px}
.msg{padding:8px 0;border-bottom:1px solid #eee}
.meta{font-size:12px;color:#666}
.row{display:flex;gap:8px}
.row input{flex:1}
`

const homeHTML = `<!doctype html>
<html lang="en">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>WebSocket Chat</title><style>` + pageCSS + `</style></head>
<body><main>
<h1>WebSocket Chat</h1>
<div class="panel">
<p>Create a direct room for two users, or join a group room with up to five users.</p>
<p><a href="/direct">Create direct room</a></p>
<p><a href="/group">Join group room</a></p>
</div>
</main></body></html>`

const directHTML = `<!doctype html>
<html lang="en">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>Direct Chat</title><style>` + pageCSS + `</style></head>
<body><main>
<h1>Direct chat</h1>
<div class="panel">
<h2>Create a room</h2>
<label for="user">Your name</label>
<input id="user" placeholder="Alice">
<button id="create">Create room</button>
</div>
<div class="panel">
<h2>Join an existing direct room</h2>
<label for="room">Room ID</label>
<input id="room" placeholder="Paste room ID">
<label for="joinUser">Your name</label>
<input id="joinUser" placeholder="Bob">
<button id="join">Join room</button>
</div>
<pre id="result"></pre>
<p>Share the room ID with exactly one other user. The backend rejects a third unique user.</p>
<script>
document.getElementById("create").onclick = async () => {
  const user_name = document.getElementById("user").value;
  const res = await fetch("/api/v1/rooms/direct", {
    method: "POST",
    headers: {"Content-Type": "application/json"},
    body: JSON.stringify({user_name})
  });
  const data = await res.json();
  document.getElementById("result").textContent = JSON.stringify(data, null, 2);
  if (data.chat_url) location.href = data.chat_url;
};
document.getElementById("join").onclick = async () => {
  const roomID = document.getElementById("room").value.trim();
  const user_name = document.getElementById("joinUser").value;
  const res = await fetch("/api/v1/rooms/" + encodeURIComponent(roomID) + "/join", {
    method: "POST",
    headers: {"Content-Type": "application/json"},
    body: JSON.stringify({user_name})
  });
  const data = await res.json();
  document.getElementById("result").textContent = JSON.stringify(data, null, 2);
  if (data.chat_url) location.href = data.chat_url;
};
</script>
</main></body></html>`

const groupHTML = `<!doctype html>
<html lang="en">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>Group Chat</title><style>` + pageCSS + `</style></head>
<body><main>
<h1>Group chat</h1>
<div class="panel">
<label for="group">Group name</label>
<input id="group" placeholder="project-alpha">
<label for="user">Your name</label>
<input id="user" placeholder="Alice">
<button id="join">Get room and connect</button>
<pre id="result"></pre>
</div>
<script>
document.getElementById("join").onclick = async () => {
  const group_name = document.getElementById("group").value;
  const user_name = document.getElementById("user").value;
  const res = await fetch("/api/v1/groups/join", {
    method: "POST",
    headers: {"Content-Type": "application/json"},
    body: JSON.stringify({group_name, user_name})
  });
  const data = await res.json();
  document.getElementById("result").textContent = JSON.stringify(data, null, 2);
  if (data.chat_url) location.href = data.chat_url;
};
</script>
</main></body></html>`

const chatHTML = `<!doctype html>
<html lang="en">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>Chat Room</title><style>` + pageCSS + `</style></head>
<body><main>
<h1>Chat room</h1>
<div class="panel">
<div id="messages"></div>
<div class="row">
<input id="body" placeholder="Type a message">
<button id="send">Send</button>
</div>
<pre id="status"></pre>
</div>
<script>
const params = new URLSearchParams(location.search);
const roomID = params.get("room_id");
const userName = params.get("user_name");
const scheme = location.protocol === "https:" ? "wss" : "ws";
const wsURL = scheme + "://" + location.host + "/ws/rooms/" + roomID + "?user_name=" + encodeURIComponent(userName || "");
const status = document.getElementById("status");
const messages = document.getElementById("messages");
const input = document.getElementById("body");
const socket = new WebSocket(wsURL);
status.textContent = "Connecting to " + wsURL;
socket.onopen = () => status.textContent = "Connected as " + userName;
socket.onclose = () => status.textContent = "Disconnected";
socket.onerror = () => status.textContent = "Connection error";
socket.onmessage = (event) => {
  const data = JSON.parse(event.data);
  if (data.type === "history") {
    data.messages.forEach(renderMessage);
    return;
  }
  if (data.type === "message") {
    renderMessage(data.message);
    return;
  }
  const div = document.createElement("div");
  div.className = "msg meta";
  div.textContent = data.type + (data.sender ? " - " + data.sender : "");
  messages.appendChild(div);
  messages.scrollTop = messages.scrollHeight;
};
document.getElementById("send").onclick = sendMessage;
input.addEventListener("keydown", (event) => {
  if (event.key === "Enter") sendMessage();
});
function sendMessage() {
  const body = input.value.trim();
  if (!body) return;
  socket.send(JSON.stringify({type: "message", body}));
  input.value = "";
}
function renderMessage(message) {
  const div = document.createElement("div");
  div.className = "msg";
  div.innerHTML = "<strong></strong><div></div><span class='meta'></span>";
  div.children[0].textContent = message.sender_name;
  div.children[1].textContent = message.body;
  div.children[2].textContent = new Date(message.created_at).toLocaleString();
  messages.appendChild(div);
  messages.scrollTop = messages.scrollHeight;
}
</script>
</main></body></html>`
