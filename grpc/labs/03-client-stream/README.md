# 03 · Client streaming

**Objective:** Aggregate a Python iterator of binary chunks into a single Go reply.

In main.go, implement the missing byte count in Upload. Use Recv repeatedly, sum the length of each byte slice, and increment the chunk count. When Recv returns io.EOF, the client has finished its sending side: send one final summary via SendAndClose. Any other receive error should be returned.

Run **python3 check.py**. The fixture includes arbitrary binary bytes, three chunks totaling six bytes, and an empty stream that should return two zeros. The server doesn't need to store the chunks.

Before the key: What does io.EOF mean here? Why can the server count the data without buffering the upload?

Retry question — Should a connection error be treated like EOF and return a summary?
