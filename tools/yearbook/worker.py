"""Trusted worker: bounded metadata + raw file frames in; binary Excel/ZIP out."""
import json
from pathlib import Path
import struct
import sys

sys.path.insert(0,str(Path(__file__).resolve().parent))
from memory_io import ToolError, MAX_FILE, convert
from batch import MAX_INPUT, MAX_FILES, process, safe_path


def emit(event):
    sys.stderr.write(json.dumps(event,ensure_ascii=False)+'\n');sys.stderr.flush()


def emit_result(result):
    # JSON escapes keep unusual source text from breaking the report channel.
    sys.stderr.write(json.dumps({'file_result': result}, ensure_ascii=True)+'\n')
    sys.stderr.flush()


def read_exact(stream,size):
    result=stream.read(size)
    if len(result)!=size: raise ToolError('invalid_request','上传内容不完整，请重新导入。')
    return result


def limits():
    try:
        import resource
        resource.setrlimit(resource.RLIMIT_AS,(384*1024**2,384*1024**2))
        resource.setrlimit(resource.RLIMIT_CPU,(240,240))
        resource.setrlimit(resource.RLIMIT_FSIZE,(0,0))
        resource.setrlimit(resource.RLIMIT_CORE,(0,0))
    except ImportError: pass  # Windows still has the parent process deadline.


def main():
    limits()
    try:
        stream=sys.stdin.buffer
        size=struct.unpack('>I',read_exact(stream,4))[0]
        if not 0<size<=1024**2: raise ToolError('invalid_request','上传元数据过大。')
        metadata=json.loads(read_exact(stream,size))
        files=metadata['files'];mode=metadata['mode'];numbered=metadata['numbered']
        if mode not in ('single','batch') or type(numbered) is not bool or not isinstance(files,list) or not 0<len(files)<=MAX_FILES:
            raise ToolError('invalid_request','上传参数不正确。')
        if mode=='single' and len(files)!=1: raise ToolError('invalid_request','单文件模式只能选择一个文件。')
        total=0
        for entry in files:
            safe_path(entry['name'])
            if type(entry['size']) is not int or not 0<=entry['size']<=MAX_INPUT: raise ToolError('invalid_request','文件大小不正确。')
            total+=entry['size']
        if total>MAX_INPUT: raise ToolError('limit_exceeded','上传总量超过 64 MiB。')
        def inputs():
            for entry in files: yield entry['name'],read_exact(stream,entry['size'])
        if mode=='single':
            name,data=next(inputs())
            if len(data)>MAX_FILE: raise ToolError('limit_exceeded','单个文件超过 20 MiB。')
            emit({'phase':'parsing','total':1,'completed':0,'current':name,'success':0,'failed':0,'ignored':0})
            try:
                output=convert(data,name,numbered)
            except ToolError as error:
                if error.code != 'runtime_unavailable':
                    emit_result(error.file_result(name))
                raise
            emit({'phase':'finished','total':1,'completed':1,'current':'','success':1,'failed':0,'ignored':0})
        else: output=process(inputs(),numbered,emit,emit_result)
        sys.stdout.buffer.write(output);sys.stdout.buffer.flush()
        return 0
    except ToolError as error:
        emit({'error':error.code,'message':error.message});return 2
    except ImportError:
        emit({'error':'runtime_unavailable','message':'工具依赖未就绪，请管理员配置内置工具环境。'});return 3
    except MemoryError:
        emit({'error':'limit_exceeded','message':'文件过大，超出内存处理上限。'});return 4
    except Exception:
        emit({'error':'invalid_request','message':'解析未完成，请检查输入文件后重试。'});return 2


if __name__=='__main__': raise SystemExit(main())
