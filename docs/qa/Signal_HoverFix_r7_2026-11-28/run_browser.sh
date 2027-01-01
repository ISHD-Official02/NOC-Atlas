#!/bin/bash
cd /tmp/noc_r7_work/qa
export NOC_WEB=/tmp/noc_r7_work/source/web NOC_QA_OUT=/tmp/noc_r7_work/qa
python definitive_live.py > definitive_live.log 2>&1; echo $? > definitive_live.exit
python interval_matrix.py > matrix.log 2>&1; echo $? > matrix.exit
