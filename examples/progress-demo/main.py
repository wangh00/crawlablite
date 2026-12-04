"""Only simulated work: no HTTP collection, result saving or business database access."""
import argparse
import time

from crawlablite import Progress


def main():
    parser = argparse.ArgumentParser(description="可选进度模拟示例，不采集真实数据")
    parser.add_argument("--total", type=int, default=20, help="本次模拟工作单元数量")
    parser.add_argument("--delay", type=float, default=0.3, help="每单元模拟耗时（秒）")
    parser.add_argument("--unknown", action="store_true", help="总量未知，只报告累计完成量")
    parser.add_argument("--fail-at", type=int, default=0, help="模拟第几个单元最终失败；0表示不模拟失败")
    args = parser.parse_args()
    if not 0 <= args.total <= 10000 or not 0 <= args.delay <= 10 or not 0 <= args.fail_at <= args.total:
        parser.error("invalid demo count/delay/fail-at")
    failed = 0
    with Progress() as progress:
        progress.start_phase("process", total=None if args.unknown else args.total,
                             unit="item", phase_label="模拟处理")
        for number in range(1, args.total + 1):
            time.sleep(args.delay)
            settled_failure = int(number == args.fail_at)
            failed += settled_failure
            progress.advance(failed=settled_failure)
    print("模拟结束：处理 %d，最终失败 %d；实际任务状态仍由退出码决定。" % (args.total, failed), flush=True)
    return 1 if failed else 0


if __name__ == "__main__":
    raise SystemExit(main())
