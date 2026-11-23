// Phép thử cục bộ: Express 5 giải mã :id chứa %2F thế nào, và URL sau khi ghép có bị rút ".." không.
// Không gọi mạng ngoài: server nghe ở 127.0.0.1 cổng ngẫu nhiên, tự đóng sau khi chạy.
const express = require(process.argv[2]); // đường dẫn tuyệt đối tới gói express 5.x có sẵn trên máy
const http = require('http');

const app = express();
app.delete('/bot-death-noti/:id', (req, res) => res.json({ id: req.params.id }));

const server = app.listen(0, '127.0.0.1', () => {
  const port = server.address().port;
  const cases = ['123', '..%2F..%2Fmanager%2Fpayment%2F12', '..%2f..%2fmanager%2fpayment%2f12'];
  let left = cases.length;
  for (const raw of cases) {
    const req = http.request({ host: '127.0.0.1', port, method: 'DELETE', path: `/bot-death-noti/${raw}` }, (res) => {
      let body = '';
      res.on('data', (c) => (body += c));
      res.on('end', () => {
        let id = null;
        try { id = JSON.parse(body).id; } catch { /* không phải JSON */ }
        const base = 'https://portal.example/api/';
        const built = id === null ? null : `${base}master/bot-death-noti/${id}`;
        const finalPath = built === null ? null : new URL(built).pathname;
        console.log(JSON.stringify({ raw, status: res.statusCode, id, built, finalPath }));
        if (--left === 0) server.close();
      });
    });
    req.end();
  }
});
