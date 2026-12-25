package pty

// DefaultRingBufferSize 默认行车记录仪容量：256KB，既能保留足够终端回放，又能严格限制内存上限防 OOM
const DefaultRingBufferSize = 256 * 1024

// RingBuffer 是固定容量的循环字节缓冲区（类似行车记录仪：写满后自动覆盖最旧字节）
// 注意：RingBuffer 本身不加锁，由所属 Session 的互斥锁统一保护，避免嵌套锁开销与死锁风险
type RingBuffer struct {
	buf  []byte
	head int
	full bool
}

func NewRingBuffer(capacity int) *RingBuffer {
	if capacity <= 0 {
		capacity = DefaultRingBufferSize
	}
	return &RingBuffer{
		buf: make([]byte, capacity),
	}
}

// Write 将字节切片写入环形缓冲区，超出容量时仅保留最新的末尾数据
func (r *RingBuffer) Write(p []byte) {
	if len(p) == 0 {
		return
	}

	capSize := len(r.buf)
	// 单次写入就超过整个缓冲区容量时，直接截取最后 capSize 字节覆盖
	if len(p) >= capSize {
		copy(r.buf, p[len(p)-capSize:])
		r.head = 0
		r.full = true
		return
	}

	// 第一段：从 head 写到数组末尾
	first := copy(r.buf[r.head:], p)
	if first < len(p) {
		// 第二段：绕回数组开头写入剩余字节
		rem := len(p) - first
		copy(r.buf[:rem], p[first:])
		r.head = rem
		r.full = true
		return
	}

	r.head += first
	if r.head == capSize {
		r.head = 0
		r.full = true
	}
}

// Snapshot 按从旧到新的时间顺序返回一份独立拷贝，调用方修改返回切片不会污染内部缓冲
func (r *RingBuffer) Snapshot() []byte {
	if !r.full {
		out := make([]byte, r.head)
		copy(out, r.buf[:r.head])
		return out
	}

	capSize := len(r.buf)
	out := make([]byte, capSize)
	// 已绕满过一圈：head 指向最旧的字节，先拷贝 [head:cap]，再拼接 [0:head]
	tailLen := copy(out, r.buf[r.head:])
	copy(out[tailLen:], r.buf[:r.head])
	return out
}

func (r *RingBuffer) Len() int {
	if r.full {
		return len(r.buf)
	}
	return r.head
}

func (r *RingBuffer) Cap() int {
	return len(r.buf)
}
