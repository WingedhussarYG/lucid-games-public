'use client';
import type {Player} from '@/lib/game';
import {sharpness} from '@/lib/player-development';
import {Progress} from './ui/progress';
export function PlayerCondition({p}:{p:Player}){return <div className="condition-pair"><div><span>체력</span><Progress value={p.fitness}/><b>{Math.round(p.fitness)}</b></div><div><span>경기 감각</span><Progress value={sharpness(p)}/><b>{Math.round(sharpness(p))}</b></div></div>;}
