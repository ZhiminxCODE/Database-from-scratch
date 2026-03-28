package db0101

type KV struct {
	mem map[string][]byte
}

func (kv *KV) Open() error {
	kv.mem = map[string][]byte{} // empty
	return nil
}

func (kv *KV) Close() error { return nil }

func (kv *KV) Get(key []byte) (val []byte, ok bool, err error) {
	val, ok = kv.mem[string(key)]
	return
}

func (kv *KV) Set(key []byte, val []byte) (updated bool, err error) {
	kv.mem[string(key)] = val // key gets converted, val stays []byte
	updated = true
	return
}

func (kv *KV) Del(key []byte) (deleted bool, err error) {
	_, ok := kv.mem[string(key)]
	if ok {
		delete(kv.mem, string(key))
		deleted = true
	}
	return
}

// QzBQWVJJOUhU https://trialofcode.org/
