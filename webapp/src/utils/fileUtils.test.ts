import { describe, expect, it } from 'vitest';
import { canPreview, getFileType } from './fileUtils';

describe('getFileType', () => {
  it.each([
    ['photo.PNG', 'image'],
    ['doc.pdf', 'pdf'],
    ['notes.md', 'text'],
    ['archive.zip', 'unknown'],
  ])('%s -> %s', (name, type) => {
    expect(getFileType(name)).toBe(type);
  });

  it('cannot preview unknown types', () => {
    expect(canPreview('archive.zip')).toBe(false);
  });
});
