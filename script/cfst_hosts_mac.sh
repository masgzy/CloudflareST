#!/usr/bin/env bash
PATH=/bin:/sbin:/usr/bin:/usr/sbin:/usr/local/bin:/usr/local/sbin:~/bin
export PATH
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)" || exit 1
cd "$SCRIPT_DIR" || exit 1
# --------------------------------------------------------------
#	项目: CloudflareSpeedTest 自动更新 Hosts
#	版本: 1.0.4
#	作者: XIU2
#	项目: https://github.com/XIU2/CloudflareSpeedTest
# --------------------------------------------------------------

_UPDATE() {
	if [[ -e nowip_hosts.txt ]]; then
		NOWIP=$(head -n 1 nowip_hosts.txt) || exit 1
	else
		echo "第一次使用，请先将 Hosts 中所有 Cloudflare CDN IP 统一改为一个 IP。"
		read -r -p "输入该 Cloudflare CDN IP 并回车：" NOWIP || exit 1
	fi
	if [[ ! "$NOWIP" =~ ^[0-9A-Fa-f:.]+$ ]]; then
		echo "[错误] 请检查旧 IP 和 nowip_hosts.txt。" >&2
		exit 1
	fi

	echo "开始测速..."
	# 这里可以自己添加、修改 CFST 的运行参数
	rm -f -- "result_hosts.txt" || exit 1
	./cfst -o "result_hosts.txt" || exit 1

	# 如果需要 "找不到满足条件的 IP 就一直循环测速下去"，那么可以将下面的两个 exit 0 改为 _UPDATE 即可
	[[ ! -e "result_hosts.txt" ]] && echo "CFST 测速结果 IP 数量为 0，跳过下面步骤..." && exit 0

	# 下面这行代码是 "找不到满足条件的 IP 就一直循环测速下去" 才需要的代码
	# 考虑到当指定了下载速度下限，但一个满足全部条件的 IP 都没找到时，CFST 就会输出所有 IP 结果
	# 因此当你指定 -sl 参数时，需要移除下面这段代码开头的 # 井号注释符，来做文件行数判断（比如下载测速数量：10 个，那么下面的值就设在为 11）
	#[[ $(cat result_hosts.txt|wc -l) > 11 ]] && echo "CFST 测速结果没有找到一个完全满足条件的 IP，重新测速..." && _UPDATE


	BESTIP=$(awk -F, 'NR == 2 {print $1; exit}' result_hosts.txt) || exit 1
	if [[ -z "$BESTIP" ]]; then
		echo "CFST 测速结果 IP 数量为 0，跳过下面步骤..."
		exit 0
	fi
	# -sp 或输入自带端口时，CSV 使用 IPv4:端口 或 [IPv6]:端口。
	# Hosts 只接受地址，不能按最后一个冒号切分裸 IPv6。
	local v4port='^([0-9.]+):[0-9]+$'
	local v6port='^\[([0-9A-Fa-f:.]+)\]:[0-9]+$'
	if [[ "$BESTIP" =~ $v4port || "$BESTIP" =~ $v6port ]]; then
		BESTIP=${BASH_REMATCH[1]}
	fi
	if [[ ! "$BESTIP" =~ ^[0-9A-Fa-f:.]+$ ]]; then
		echo "[错误] 新 IP（$BESTIP）格式非法，已中止替换 Hosts！" >&2
		exit 1
	fi

	# 只匹配首列完整地址，保留缩进、主机名及注释。
	escaped_ip=${NOWIP//./\\.}
	pattern="^([[:blank:]]*)${escaped_ip}([[:blank:]]+)"
	if ! grep -Eq "$pattern" /etc/hosts; then
		echo "[错误] 未能在 Hosts 地址列找到 $NOWIP，未更新。" >&2
		exit 1
	fi

	state=$(mktemp ./nowip_hosts.txt.XXXXXX) || exit 1
	trap 'rm -f "$state"' EXIT
	printf '%s\n' "$BESTIP" > "$state" || exit 1
	if [[ "$NOWIP" != "$BESTIP" ]]; then
		# GNU 和 BSD sed 均支持带备份后缀的 -i。
		if [[ -d /etc/hosts_backup ]] || ! sed -E -i_backup "s|$pattern|\1${BESTIP}\2|" /etc/hosts; then
			echo "[错误] 备份或替换 Hosts 失败，未更新 IP 记录。" >&2
			exit 1
		fi
	fi
	if ! mv -f "$state" nowip_hosts.txt; then
		echo "[错误] Hosts 当前地址为 $BESTIP，请同步 nowip_hosts.txt。" >&2
		exit 1
	fi
	echo "完成。旧 IP 为 $NOWIP，新 IP 为 $BESTIP。"
}

_UPDATE
