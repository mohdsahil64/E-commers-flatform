import type { RouteLocationNormalized } from 'vue-router'
import { seoOrigin, type SeoInput } from '@/composables/useSeo'

function page(path: string, title: string, description: string, keywords: string): SeoInput {
  const url = seoOrigin() + path
  return {
    title,
    brandSuffix: false,
    description,
    keywords,
    robots: 'index, follow',
    canonicalPath: path,
    jsonLd: {
      '@context': 'https://schema.org',
      '@type': 'WebPage',
      name: title,
      description,
      url,
    },
  }
}

const REGISTER = () => page(
  '/seller/register',
  'ZOLIDO Seller Register — Sell on ZOLIDO',
  'ZOLIDO seller register. Create your ZOLIDO seller account and sell fashion online. List products, manage orders and get paid on ZOLIDO.',
  'ZOLIDO seller, ZOLIDO seller register, sell on ZOLIDO, become a ZOLIDO seller, ZOLIDO seller sign up, ZOLIDO seller desk',
)

const LOGIN = () => page(
  '/seller/login',
  'ZOLIDO Seller Login',
  'ZOLIDO seller login. Sign in to your ZOLIDO seller desk to manage products, orders, shipments and settlements.',
  'ZOLIDO seller login, ZOLIDO seller sign in, sell on ZOLIDO, ZOLIDO seller desk',
)

const FORGOT = () => page(
  '/seller/forgot-password',
  'ZOLIDO Seller Forgot Password',
  'Reset your ZOLIDO seller password and get back to your seller desk.',
  'ZOLIDO seller forgot password, ZOLIDO seller reset password, ZOLIDO seller login',
)

export function seoForSellerRoute(to: RouteLocationNormalized): SeoInput {
  const name = String(to.name || '')
  if (name === 'register') return REGISTER()
  if (name === 'login') return LOGIN()
  if (name === 'forgot-password') return FORGOT()
  return {
    title: 'ZOLIDO Seller Desk',
    brandSuffix: false,
    description: 'ZOLIDO seller desk.',
    keywords: '',
    robots: 'noindex, nofollow',
    jsonLd: null,
  }
}
