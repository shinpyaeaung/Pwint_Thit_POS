// Synthetic mail only. No forwarding or network read endpoint.
const fs = require('node:fs')
const https = require('node:https')
const net = require('node:net')
const pending = new Map()
const server = https.createServer({
  key: fs.readFileSync('/mailbox.key'),
  cert: fs.readFileSync('/mailbox.crt'),
}, async (req, res) => {
  try {
    if (req.method !== 'POST' || req.url !== '/emails') throw Error()
    let body = ''
    for await (const chunk of req) {
      body += chunk
      if (body.length > 4096) throw Error()
    }
    const { to, text } = JSON.parse(body)
    const code = /verification code is (\d{6})\./.exec(text)?.[1]
    if (!code || !Array.isArray(to) || to.length !== 1 ||
        !/^(owner|staff)@example\.invalid$/.test(to[0])) throw Error()
    pending.set(to[0], { code, until: Date.now() + 300000 })
    res.writeHead(200).end('{}')
  } catch {
    res.writeHead(400).end()
  }
})
server.listen(8443)
process.umask(0o077)
net.createServer(socket => {
  socket.on('error', () => socket.destroy())
  socket.once('data', data => {
    const key = data.toString()
    const entry = pending.get(key)
    pending.delete(key)
    socket.end(entry && entry.until > Date.now() ? entry.code : '')
  })
}).listen('/tmp/synthetic.sock')
