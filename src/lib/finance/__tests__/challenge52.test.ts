import { describe, expect, test } from 'vitest';

import { getChallengeEndDate, getChallengeTarget, getChallengeWeekAmount } from '@/lib/finance/challenge52.ts';

describe('52-week challenge', () => {
    test('the target is 1378 times the base', () => {
        expect(getChallengeTarget(100)).toBe(137800);
        expect(getChallengeTarget(500)).toBe(689000);
    });

    test('week amounts grow by the base and stay inside 1-52', () => {
        expect(getChallengeWeekAmount(500, 1)).toBe(500);
        expect(getChallengeWeekAmount(500, 52)).toBe(26000);
        expect(getChallengeWeekAmount(500, 0)).toBe(500);
        expect(getChallengeWeekAmount(500, 99)).toBe(26000);
    });

    test('the end date is 52 weeks (364 days) later', () => {
        expect(getChallengeEndDate(new Date(2026, 11, 22))).toBe('2027-12-21');
        expect(getChallengeEndDate(new Date(2027, 0, 1))).toBe('2027-12-31');
    });
});
