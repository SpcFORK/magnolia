#!/bin/bash
# toolchain-all.sh — run every rebuild-toolchain stage in order; each stage is
# idempotent (re-creates what /tmp lost), so an interrupted run resumes by
# simply being relaunched.
cd /home/user/magnolia || exit 1
for s in 1.4 1.19 1.20 1.22 1.24 1.26 magnolia; do
	echo "=== STAGE $s ==="
	bash tools/rebuild-toolchain.sh "$s" || { echo "STAGE-$s-FAILED"; exit 1; }
done
echo TOOLCHAIN-CHAIN-DONE
