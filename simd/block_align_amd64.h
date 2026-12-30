// BLOCKALIGN and BLOCKALIGN_LONG start the block loop that follows them at byte
// 18 or 27 of a 32-byte code window. PCALIGN pads to the window, and two or
// three nine-byte NOPs shift the loop head. They sit before the label, so they
// run once per call.
//
// This works around the Intel JCC erratum. On Skylake-derived cores, a jump or
// a macro-fused compare-and-jump that crosses or ends on a 32-byte boundary is
// kept out of the decoded-uop cache, which measured ~10% slower on the pair
// kernel at 4KiB. Without a fixed offset, whether that happens depends on where
// the linker places each kernel.
//
// The offset that fits depends on the loop's exact bytes.
// block_align_amd64_test.go fails if an edit moves a branch onto a boundary,
// and logs the positions needed to pick a new offset.
#define BLOCKALIGN \
	PCALIGN $32; \
	BYTE $0x66; BYTE $0x0F; BYTE $0x1F; BYTE $0x84; BYTE $0x00; BYTE $0x00; BYTE $0x00; BYTE $0x00; BYTE $0x00; \
	BYTE $0x66; BYTE $0x0F; BYTE $0x1F; BYTE $0x84; BYTE $0x00; BYTE $0x00; BYTE $0x00; BYTE $0x00; BYTE $0x00

#define BLOCKALIGN_LONG \
	BLOCKALIGN; \
	BYTE $0x66; BYTE $0x0F; BYTE $0x1F; BYTE $0x84; BYTE $0x00; BYTE $0x00; BYTE $0x00; BYTE $0x00; BYTE $0x00
