import copy from './data/media-copy.json';

const words = copy as Record<string, Record<string, string>>;

/** Keep keys and fields in the save when possible so switching language also updates old mail. */
export function sportsEventText(
  key: string,
  fields: readonly (string | number)[] = [],
  locale = 'ko-KR',
  localizeField: (value: string) => string = value => value,
): string {
  const template = words[locale]?.[key] ?? words['en-GB']?.[key] ?? words['ko-KR'][key];
  if (template === undefined) return key;
  return template.replace(/\{(\d+)\}/g, (_, index: string) => {
    const field = fields[Number(index)];
    return field === undefined ? '' : localizeField(String(field));
  });
}
