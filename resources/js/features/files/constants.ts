export const MAX_FILE_SIZE = 10 * 1024 * 1024;
export const ACCEPTED_EXTENSIONS = ['.txt', '.md', '.markdown', '.csv', '.json', '.log'];
export const ACCEPT_ATTRIBUTE = ACCEPTED_EXTENSIONS.join(',');

export function fileValidationError(file: File) {
    const name = file.name.toLowerCase();
    if (!ACCEPTED_EXTENSIONS.some((extension) => name.endsWith(extension))) {
        return '仅支持 TXT、Markdown、CSV、JSON 和 LOG 文本文件';
    }
    if (file.size > MAX_FILE_SIZE) {
        return '文件超过 10 MB，请选择较小的文件';
    }
    return '';
}
