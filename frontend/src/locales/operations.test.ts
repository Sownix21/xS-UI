import { describe, expect, it } from 'vitest'
import { operations } from './operations'
import { payMessages } from './pay'
import { release } from './release'

describe('operator translations', () => {
  for (const dictionary of [operations, payMessages, release]) {
    it('supplies every key in the six panel languages', () => {
      expect(Object.keys(dictionary).sort()).toEqual(['en', 'fa', 'ru', 'vi', 'zhHans', 'zhHant'])
      for (const translations of Object.values(dictionary)) {
        expect(Object.keys(translations).sort()).toEqual(Object.keys(dictionary.en).sort())
        for (const value of Object.values(translations)) expect(String(value).trim()).not.toBe('')
      }
    })
  }
})
