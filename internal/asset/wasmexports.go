package asset

import (
	"encoding/binary"
	"fmt"
	"sort"
)

// wasmExportSectionID 是 WebAssembly 二进制格式里的 export section id。
const wasmExportSectionID = 7

// WasmExports 从 wasm 字节的 export section 里抽出导出名（排序）。
//
// 与 WasmImports 同一条理由：入口是否存在必须看字节，不能信元数据。没有
// export section 的模块是合法的（返回空列表、nil 错误），「入口不在导出表里」
// 由调用方判定 —— 解析器只回答「导出了什么」。
func WasmExports(b []byte) ([]string, error) {
	r := &wasmReader{b: b}
	magic, err := r.bytes(4)
	if err != nil {
		return nil, fmt.Errorf("%w: wasm magic: %v", ErrInvalidArtifact, err)
	}
	if string(magic) != "\x00asm" {
		return nil, fmt.Errorf("%w: missing wasm magic", ErrInvalidArtifact)
	}
	version, err := r.bytes(4)
	if err != nil {
		return nil, fmt.Errorf("%w: wasm version: %v", ErrInvalidArtifact, err)
	}
	if binary.LittleEndian.Uint32(version) != 1 {
		return nil, fmt.Errorf("%w: unsupported wasm binary version %d", ErrInvalidArtifact,
			binary.LittleEndian.Uint32(version))
	}

	var exports []string
	for r.remaining() > 0 {
		id, err := r.u8()
		if err != nil {
			return nil, fmt.Errorf("%w: section id: %v", ErrInvalidArtifact, err)
		}
		size, err := r.u32()
		if err != nil {
			return nil, fmt.Errorf("%w: section %d size: %v", ErrInvalidArtifact, id, err)
		}
		payload, err := r.bytes(int(size))
		if err != nil {
			return nil, fmt.Errorf("%w: section %d payload: %v", ErrInvalidArtifact, id, err)
		}
		if int(id) != wasmExportSectionID {
			continue
		}
		exports, err = parseExportSection(payload)
		if err != nil {
			return nil, err
		}
	}
	sort.Strings(exports)
	return exports, nil
}

// parseExportSection 读 vec(export)：name + kind + index。
func parseExportSection(payload []byte) ([]string, error) {
	r := &wasmReader{b: payload}
	count, err := r.u32()
	if err != nil {
		return nil, fmt.Errorf("%w: export count: %v", ErrInvalidArtifact, err)
	}
	out := make([]string, 0, count)
	for i := uint32(0); i < count; i++ {
		name, err := r.name()
		if err != nil {
			return nil, err
		}
		if _, err := r.u8(); err != nil { // kind: func / table / memory / global
			return nil, fmt.Errorf("%w: export kind: %v", ErrInvalidArtifact, err)
		}
		if _, err := r.u32(); err != nil { // index
			return nil, fmt.Errorf("%w: export index: %v", ErrInvalidArtifact, err)
		}
		out = append(out, name)
	}
	return out, nil
}
