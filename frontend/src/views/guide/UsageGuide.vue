<template>
  <main class="usage-guide">
    <header class="guide-heading"><h1>{{ text.title }}</h1></header>

    <div class="guide-layout">
      <nav class="guide-outline" :aria-label="text.contents">
        <strong>{{ text.contents }}</strong>
        <button type="button" @click="jumpTo('flow')"><span aria-hidden="true">01</span>{{ text.flowTitle }}</button>
        <button type="button" @click="jumpTo('modules')"><span aria-hidden="true">02</span>{{ text.modulesTitle }}</button>
        <button type="button" @click="jumpTo('skills')"><span aria-hidden="true">03</span>{{ text.skillsTitle }}</button>
        <button type="button" @click="jumpTo('notes')"><span aria-hidden="true">04</span>{{ text.notesTitle }}</button>
      </nav>
      <div class="guide-document">
        <section ref="flowSection" class="guide-section guide-flow" aria-labelledby="guide-flow-title">
          <div class="guide-section-heading"><h2 id="guide-flow-title" tabindex="-1"><span aria-hidden="true">01</span>{{ text.flowTitle }}</h2></div>
          <ol class="guide-flow-steps">
            <li v-for="(step,index) in text.steps" :key="step.key" class="guide-flow-step" :data-step="index+1">
              <span class="guide-step-number" aria-hidden="true">{{ index+1 }}</span>
              <div class="guide-step-content">
                <h3><router-link v-if="canVisit(step.path)" :to="step.path">{{ step.title }}<font-awesome-icon :icon="['fa','arrow-right']" aria-hidden="true"/></router-link><span v-else>{{ step.title }}</span><small v-if="step.optional">{{ text.optional }}</small></h3>
                <p>{{ step.description }}</p>
              </div>
            </li>
          </ol>
          <p class="guide-repeat"><font-awesome-icon :icon="['fa','redo']" aria-hidden="true"/><span><strong>{{ text.repeatTitle }}</strong>{{ text.repeat }}</span></p>
          <p class="guide-concept-summary">{{ text.conceptSummary }}</p>
        </section>

        <section ref="modulesSection" class="guide-section guide-modules" aria-labelledby="guide-modules-title">
          <div class="guide-section-heading"><h2 id="guide-modules-title" tabindex="-1"><span aria-hidden="true">02</span>{{ text.modulesTitle }}</h2></div>
          <section v-for="group in visibleGroups" :key="group.key" class="guide-module-group" :aria-labelledby="'guide-group-'+group.key">
            <h3 :id="'guide-group-'+group.key">{{ group.title }}</h3>
            <dl><div v-for="item in group.items" :key="item.key" class="guide-module-row"><dt><router-link :to="item.path" class="guide-module-link">{{ item.title }}<font-awesome-icon :icon="['fa','arrow-right']" aria-hidden="true"/></router-link></dt><dd>{{ item.description }}</dd></div></dl>
          </section>
        </section>

        <section ref="skillsSection" class="guide-section guide-skills" aria-labelledby="guide-skills-title">
          <div class="guide-section-heading"><h2 id="guide-skills-title" tabindex="-1"><span aria-hidden="true">03</span>{{ text.skillsTitle }}</h2></div>
          <div class="guide-skill-grid">
            <article v-for="skill in text.skills" :key="skill.name" class="guide-skill-card" :aria-labelledby="skill.name+'-title'">
              <span class="guide-skill-purpose">{{ skill.purpose }}</span>
              <h3 :id="skill.name+'-title'">{{ skill.name }}</h3>
              <p class="guide-skill-description">{{ skill.description }}</p>
              <p class="guide-skill-requirement">{{ skill.requirement }}</p>
              <div class="guide-skill-actions">
                <el-button type="primary" :loading="downloads[skill.name].busy.value" :aria-label="text.download+' '+skill.name" @click="downloads[skill.name].download">{{ downloads[skill.name].busy.value ? text.downloading : text.download }}</el-button>
                <el-button v-if="skill.name==='crawlablite-control'" @click="connectionOpen=true">{{ text.connection }}</el-button>
              </div>
              <p v-if="downloads[skill.name].failed.value" role="alert" class="guide-skill-error">{{ text.downloadError }}</p>
            </article>
          </div>
          <details class="guide-skill-setup">
            <summary>{{ text.skillSetupTitle }}</summary>
            <ol><li v-for="step in text.skillSetup" :key="step.title"><strong>{{ step.title }}</strong><p>{{ step.description }}</p></li></ol>
            <p class="guide-skill-security">{{ text.skillSecurity }}<router-link v-if="canVisit('/tokens')" to="/tokens">{{ text.tokenLink }}</router-link></p>
          </details>
        </section>

        <section ref="notesSection" class="guide-section guide-notes" aria-labelledby="guide-notes-title">
          <div class="guide-section-heading"><h2 id="guide-notes-title" tabindex="-1"><span aria-hidden="true">04</span>{{ text.notesTitle }}</h2></div>
          <details v-for="(item,index) in text.notes" :key="index"><summary>{{ item.title }}</summary><p>{{ item.description }}</p></details>
        </section>
      </div>

    </div>
    <token-skill-help v-if="connectionOpen" v-model="connectionOpen"/>
  </main>
</template>

<script setup lang="ts">
import {computed,ref} from 'vue';
import {useStore} from 'vuex';
import {useI18n} from 'vue-i18n';
import {guideZh,guideEn} from './guideContent';
import {useSkillDownload} from '@/services/skill';
import TokenSkillHelp from '@/components/token/TokenSkillHelp.vue';

const store=useStore<RootStoreState>(),{locale}=useI18n();
const text=computed(()=>String(locale.value).startsWith('zh')?guideZh:guideEn);
const downloads={
  'crawlablite-adapt':useSkillDownload('crawlablite-adapt'),
  'crawlablite-control':useSkillDownload('crawlablite-control'),
};
const connectionOpen=ref(false);
// Mirror visible sidebar links; this read-only page never grants permissions.
const canVisit=(path:string)=>{
  if(path==='/users'&&store.getters['user/me']?.role!=='admin')return false;
  const items=store.getters['layout/sidebarMenuItems'] as MenuItem[];
  return Array.isArray(items)&&items.some(item=>item.path===path);
};
const visibleModules=computed(()=>text.value.modules.filter(item=>canVisit(item.path)));
const visibleGroups=computed(()=>text.value.moduleGroups.map(group=>({
  ...group,items:visibleModules.value.filter(item=>group.members.includes(item.key)),
})).filter(group=>group.items.length));
const flowSection=ref<HTMLElement>(),modulesSection=ref<HTMLElement>(),skillsSection=ref<HTMLElement>(),notesSection=ref<HTMLElement>();
const jumpTo=(target:'flow'|'modules'|'skills'|'notes')=>{
  const section={flow:flowSection,modules:modulesSection,skills:skillsSection,notes:notesSection}[target]?.value;
  section?.querySelector('h2')?.focus({preventScroll:true});
  section?.scrollIntoView({block:'start',behavior:window.matchMedia('(prefers-reduced-motion: reduce)').matches?'auto':'smooth'});
};
</script>

<style scoped>
.usage-guide{max-width:1280px;margin:0 auto;padding:28px 32px 40px;box-sizing:border-box;color:var(--cl-info-color,#293e33);min-width:0}
.guide-heading{margin-bottom:24px}.guide-heading h1{font-size:26px;font-weight:600;margin:0 0 9px}.guide-heading p{font-size:13px;line-height:1.8;color:#70796e;margin:0}
.guide-layout{display:grid;grid-template-columns:minmax(0,1fr) 146px;gap:32px;align-items:start}
.guide-document{grid-column:1;grid-row:1;padding:28px 32px;background:#fff;border:1px solid #e2e6de;border-radius:9px;min-width:0}
.guide-section{scroll-margin-top:24px}.guide-section+.guide-section{margin-top:32px;padding-top:30px;border-top:1px solid #e6eae2}
.guide-section-heading{margin-bottom:20px}.guide-section-heading h2{display:flex;align-items:baseline;gap:12px;font-size:19px;line-height:1.5;font-weight:600;margin:0 0 7px;color:#29372c}.guide-section-heading h2>span{font:12px/1.5 Consolas,monospace;color:#8b9686}
.guide-section-heading p{font-size:12px;line-height:1.8;color:#70796e;margin:0}
.guide-flow-steps{padding:0;margin:0;list-style:none}.guide-flow-step{display:flex;align-items:flex-start;gap:16px;min-width:0;padding:0 0 15px}.guide-flow-step:last-child{padding-bottom:0}
.guide-step-number{flex-shrink:0;display:grid;place-items:center;width:26px;height:26px;margin-top:1px;border:1px solid #dce5d5;border-radius:50%;background:#f6f9f2;color:#55734b;font:12px/1 Consolas,monospace}
.guide-step-content{min-width:0}.guide-step-content h3{display:flex;align-items:center;flex-wrap:wrap;gap:10px;font-size:14px;line-height:1.7;font-weight:600;margin:0}.guide-step-content h3 small{font-size:11px;line-height:1.6;color:#7c8775;font-weight:400}
.guide-step-content h3 a,.guide-module-link{display:inline-flex;align-items:center;gap:10px;min-height:26px;color:#355c3b;text-decoration:none}.guide-step-content h3 a:hover,.guide-module-link:hover{color:#2f6b50;text-decoration:underline;text-underline-offset:3px}.guide-step-content svg,.guide-module-link svg{font-size:9px;color:#7c9474}
.guide-step-content p{font-size:12px;line-height:1.8;color:#667260;margin:3px 0 0}
.guide-repeat{display:flex;align-items:baseline;gap:10px;font-size:12px;line-height:1.9;margin:20px 0 0;padding:11px 14px;background:#f4f7f0;border-left:2px solid #9bb28c;color:#61705a}.guide-repeat>svg{color:#7f9874;font-size:10px;flex-shrink:0}.guide-repeat strong{font-weight:600;color:#415b38;margin-right:8px}
.guide-concept-summary{font-size:11px;line-height:1.8;color:#77816f;margin:12px 0 0}
.guide-module-group+.guide-module-group{margin-top:22px}.guide-module-group h3{font-size:14px;line-height:1.7;font-weight:600;color:#404f37;margin:0 0 6px}.guide-module-group dl{margin:0}.guide-module-row{display:grid;grid-template-columns:124px minmax(0,1fr);gap:14px;align-items:baseline;padding:9px 0;border-bottom:1px solid #f0f2ed}.guide-module-row:last-child{border-bottom:0}.guide-module-row dt{font-size:12px;font-weight:500;min-width:0}.guide-module-row dd{font-size:12px;line-height:1.9;color:#697561;margin:0;min-width:0}
.guide-notes details{font-size:12px;border-bottom:1px solid #e9ede4}.guide-notes summary{cursor:pointer;padding:12px 0;line-height:1.8;color:#4e6244}.guide-notes details p{margin:0 0 15px;color:#687560;line-height:1.9}
.guide-skill-grid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:16px}
.guide-skill-card{display:flex;flex-direction:column;align-items:flex-start;min-width:0;padding:22px;border:1px solid var(--ui-border,#e2e8f0);border-radius:8px;background:var(--ui-panel,#fff)}
.guide-skill-purpose{font-size:12px;font-weight:600;color:var(--ui-accent,#16a34a)}
.guide-skill-card h3{font-size:17px;font-weight:650;line-height:1.5;margin:8px 0 12px;color:var(--ui-text,#17212f);overflow-wrap:anywhere}
.guide-skill-description{font-size:13px;line-height:1.9;color:var(--ui-secondary,#536274);margin:0 0 12px}
.guide-skill-requirement{font-size:12px;line-height:1.8;color:var(--ui-muted,#718096);margin:0 0 18px}
.guide-skill-actions{display:flex;flex-wrap:wrap;align-items:center;gap:8px;margin-top:auto}.guide-skill-actions .el-button+.el-button{margin-left:0}
.guide-skill-error{font-size:12px;line-height:1.8;color:var(--el-color-danger,#dc2626);margin:12px 0 0}
.guide-skill-setup{margin-top:16px;font-size:12px;line-height:1.9;color:var(--ui-secondary,#536274)}
.guide-skill-setup summary{padding:10px 0;cursor:pointer;color:var(--ui-text,#17212f);font-weight:500}
.guide-skill-setup ol{padding-left:22px;margin:6px 0 16px}.guide-skill-setup li+li{margin-top:12px}.guide-skill-setup li p{margin:3px 0 0;color:var(--ui-muted,#718096)}
.guide-skill-security{margin:0;padding:12px 14px;background:var(--ui-raised,#f8fafc);border:1px solid var(--ui-border,#e2e8f0);border-radius:6px}
.guide-skill-security a{display:inline-block;color:var(--ui-accent,#16a34a);margin-left:8px;text-underline-offset:3px}
.guide-outline{grid-column:2;grid-row:1;position:sticky;top:28px;padding:3px 0 3px 17px;border-left:1px solid #dfe5d8}.guide-outline>strong{display:block;font-size:11px;font-weight:500;color:#7c8874;margin-bottom:12px}.guide-outline button{display:flex;align-items:baseline;gap:10px;padding:8px 0;border:0;background:none;color:#617158;font:inherit;font-size:12px;line-height:1.7;text-align:left;cursor:pointer}.guide-outline button span{font:10px/1.7 Consolas,monospace;color:#8a9781}.guide-outline button:hover{color:#2f6b50}
.usage-guide a:focus-visible,.usage-guide summary:focus-visible,.usage-guide button:focus-visible{outline:2px solid #628657;outline-offset:3px;border-radius:3px}.guide-section-heading h2:focus-visible{outline:2px solid #a4b795;outline-offset:6px}
@media(max-width:1100px){.guide-layout{grid-template-columns:minmax(0,1fr);gap:18px}.guide-outline{grid-column:1;grid-row:1;position:static;border-left:0;padding:0;display:flex;align-items:center;flex-wrap:wrap;gap:6px 20px}.guide-outline>strong{margin:0}.guide-outline button{padding:6px 0}.guide-document{grid-row:2;padding:24px}}
@media(max-width:700px){.usage-guide{padding:20px 16px 28px}.guide-heading{margin-bottom:15px}.guide-heading h1{font-size:23px}.guide-heading p{font-size:12px}.guide-document{padding:20px 16px}.guide-outline{gap:4px 16px}.guide-outline>strong{width:100%;font-size:10px}.guide-outline button{gap:6px;font-size:11px}.guide-section-heading h2{font-size:18px;gap:10px}.guide-flow-step{gap:11px;padding-bottom:18px}.guide-step-number{width:23px;height:23px}.guide-step-content h3{font-size:13px}.guide-module-row{grid-template-columns:1fr;gap:1px;padding:9px 0}.guide-module-row dd{font-size:11px}.guide-repeat{padding:10px;gap:8px;font-size:11px}.guide-section+.guide-section{margin-top:25px;padding-top:24px}}
@media(max-width:800px){.guide-skill-grid{grid-template-columns:minmax(0,1fr)}.guide-skill-card{padding:18px}}
</style>
